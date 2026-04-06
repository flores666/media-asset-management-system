-- =========================================================
-- MAM MVP PostgreSQL DDL
-- Services:
--   1) ingest
--   2) asset (asset api + orchestrator)
--   3) transcoding
-- =========================================================

-- Optional extensions
create extension if not exists pgcrypto;
create extension if not exists pg_trgm;

-- =========================================================
-- Common helpers
-- =========================================================

create or replace function public.set_updated_at()
returns trigger
language plpgsql
as $$
begin
    new.updated_at = now();
    return new;
end;
$$;

-- =========================================================
-- SCHEMAS
-- =========================================================

create schema if not exists ingest;
create schema if not exists asset;
create schema if not exists transcoding;

-- =========================================================
-- INGEST SCHEMA
-- =========================================================

create table if not exists ingest.upload_sessions (
    id uuid primary key default gen_random_uuid(),
    asset_id uuid not null,
    upload_type text not null default 'multipart',
    status text not null,
    bucket text not null,
    object_key text not null,
    original_filename text not null,
    content_type text,
    expected_size_bytes bigint,
    uploaded_size_bytes bigint not null default 0,
    checksum text,
    storage_upload_id text,
    initiated_by uuid,
    started_at timestamptz not null default now(),
    completed_at timestamptz,
    failed_at timestamptz,
    error_message text,

    constraint chk_upload_sessions_upload_type
        check (upload_type in ('multipart', 'direct', 'single')),

    constraint chk_upload_sessions_status
        check (status in ('created', 'uploading', 'completed', 'failed', 'aborted')),

    constraint chk_upload_sessions_expected_size_bytes
        check (expected_size_bytes is null or expected_size_bytes >= 0),

    constraint chk_upload_sessions_uploaded_size_bytes
        check (uploaded_size_bytes >= 0),

    constraint chk_upload_sessions_completion_timestamps
        check (
            (status = 'completed' and completed_at is not null)
            or
            (status <> 'completed')
        )
);

create table if not exists ingest.upload_parts (
    id bigserial primary key,
    upload_session_id uuid not null references ingest.upload_sessions(id) on delete cascade,
    part_number int not null,
    etag text,
    checksum text,
    size_bytes bigint not null,
    status text not null,
    uploaded_at timestamptz not null default now(),

    constraint uq_upload_parts_session_part
        unique (upload_session_id, part_number),

    constraint chk_upload_parts_part_number
        check (part_number > 0),

    constraint chk_upload_parts_size_bytes
        check (size_bytes > 0),

    constraint chk_upload_parts_status
        check (status in ('uploaded', 'confirmed', 'failed'))
);

create table if not exists ingest.upload_events (
    id bigserial primary key,
    upload_session_id uuid not null references ingest.upload_sessions(id) on delete cascade,
    event_type text not null,
    payload jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint chk_upload_events_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create table if not exists ingest.upload_outbox (
    id bigserial primary key,
    aggregate_type text not null,
    aggregate_id uuid not null,
    event_type text not null,
    payload jsonb not null,
    created_at timestamptz not null default now(),
    published_at timestamptz,

    constraint chk_upload_outbox_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create index if not exists idx_ingest_upload_sessions_asset_id
    on ingest.upload_sessions(asset_id);

create index if not exists idx_ingest_upload_sessions_status
    on ingest.upload_sessions(status);

create index if not exists idx_ingest_upload_sessions_started_at
    on ingest.upload_sessions(started_at desc);

create index if not exists idx_ingest_upload_parts_session_id
    on ingest.upload_parts(upload_session_id);

create index if not exists idx_ingest_upload_parts_status
    on ingest.upload_parts(status);

create index if not exists idx_ingest_upload_events_session_id
    on ingest.upload_events(upload_session_id);

create index if not exists idx_ingest_upload_events_created_at
    on ingest.upload_events(created_at desc);

create index if not exists idx_ingest_upload_outbox_unpublished
    on ingest.upload_outbox(created_at)
    where published_at is null;

-- =========================================================
-- ASSET SCHEMA
-- =========================================================

create table if not exists asset.assets (
    id uuid primary key default gen_random_uuid(),
    external_key text,
    title text not null,
    description text,
    asset_type text not null default 'video',
    status text not null,
    workflow_state text not null,
    source text,
    uploader_id uuid,
    original_filename text,
    original_bucket text,
    original_object_key text,
    duration_ms bigint,
    file_size_bytes bigint,
    metadata jsonb not null default '{}'::jsonb,
    technical_metadata jsonb not null default '{}'::jsonb,
    error_message text,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    constraint uq_assets_external_key
        unique (external_key),

    constraint chk_assets_asset_type
        check (asset_type in ('video', 'audio', 'image', 'document')),

    constraint chk_assets_status
        check (status in ('created', 'uploaded', 'probing', 'processing', 'ready', 'failed', 'archived')),

    constraint chk_assets_workflow_state
        check (workflow_state in (
            'new',
            'awaiting_upload',
            'uploaded',
            'probe_done',
            'derivatives_ready',
            'completed',
            'failed'
        )),

    constraint chk_assets_duration_ms
        check (duration_ms is null or duration_ms >= 0),

    constraint chk_assets_file_size_bytes
        check (file_size_bytes is null or file_size_bytes >= 0),

    constraint chk_assets_metadata_object
        check (jsonb_typeof(metadata) = 'object'),

    constraint chk_assets_technical_metadata_object
        check (jsonb_typeof(technical_metadata) = 'object')
);

create trigger trg_asset_assets_set_updated_at
before update on asset.assets
for each row
execute function public.set_updated_at();

create table if not exists asset.asset_tags (
    asset_id uuid not null references asset.assets(id) on delete cascade,
    tag text not null,
    created_at timestamptz not null default now(),

    constraint pk_asset_tags primary key (asset_id, tag),
    constraint chk_asset_tags_not_blank check (btrim(tag) <> '')
);

create table if not exists asset.asset_files (
    id uuid primary key default gen_random_uuid(),
    asset_id uuid not null references asset.assets(id) on delete cascade,
    file_role text not null,
    storage_type text not null default 's3',
    bucket text not null,
    object_key text not null,
    mime_type text,
    size_bytes bigint,
    checksum text,
    metadata jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint uq_asset_files_role_object
        unique (asset_id, file_role, object_key),

    constraint chk_asset_files_file_role
        check (file_role in (
            'original',
            'proxy_mp4',
            'hls_manifest',
            'hls_segment',
            'thumbnail',
            'poster',
            'subtitle'
        )),

    constraint chk_asset_files_storage_type
        check (storage_type in ('s3', 'minio', 'filesystem', 'http')),

    constraint chk_asset_files_size_bytes
        check (size_bytes is null or size_bytes >= 0),

    constraint chk_asset_files_metadata_object
        check (jsonb_typeof(metadata) = 'object')
);

create table if not exists asset.asset_versions (
    id bigserial primary key,
    asset_id uuid not null references asset.assets(id) on delete cascade,
    version_no int not null,
    title text not null,
    description text,
    metadata jsonb not null,
    changed_by uuid,
    created_at timestamptz not null default now(),

    constraint uq_asset_versions_asset_version
        unique (asset_id, version_no),

    constraint chk_asset_versions_version_no
        check (version_no > 0),

    constraint chk_asset_versions_metadata_object
        check (jsonb_typeof(metadata) = 'object')
);

create table if not exists asset.processing_jobs (
    id uuid primary key default gen_random_uuid(),
    asset_id uuid not null references asset.assets(id) on delete cascade,
    job_type text not null,
    status text not null,
    priority int not null default 100,
    requested_by text not null default 'system',
    depends_on_job_id uuid references asset.processing_jobs(id) on delete set null,
    payload jsonb not null default '{}'::jsonb,
    result jsonb not null default '{}'::jsonb,
    attempt_count int not null default 0,
    max_attempts int not null default 3,
    scheduled_at timestamptz not null default now(),
    started_at timestamptz,
    finished_at timestamptz,
    error_message text,
    created_at timestamptz not null default now(),

    constraint chk_processing_jobs_job_type
        check (job_type in ('probe', 'proxy', 'hls', 'thumbnails')),

    constraint chk_processing_jobs_status
        check (status in ('pending', 'queued', 'running', 'completed', 'failed', 'canceled')),

    constraint chk_processing_jobs_priority
        check (priority >= 0),

    constraint chk_processing_jobs_attempt_count
        check (attempt_count >= 0),

    constraint chk_processing_jobs_max_attempts
        check (max_attempts > 0),

    constraint chk_processing_jobs_payload_object
        check (jsonb_typeof(payload) = 'object'),

    constraint chk_processing_jobs_result_object
        check (jsonb_typeof(result) = 'object'),

    constraint chk_processing_jobs_finished_at
        check (
            (status in ('completed', 'failed', 'canceled') and finished_at is not null)
            or
            (status not in ('completed', 'failed', 'canceled'))
        )
);

create table if not exists asset.workflow_transitions (
    id bigserial primary key,
    asset_id uuid not null references asset.assets(id) on delete cascade,
    from_state text,
    to_state text not null,
    reason text,
    payload jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint chk_workflow_transitions_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create table if not exists asset.asset_outbox (
    id bigserial primary key,
    aggregate_type text not null,
    aggregate_id uuid not null,
    event_type text not null,
    payload jsonb not null,
    created_at timestamptz not null default now(),
    published_at timestamptz,

    constraint chk_asset_outbox_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create index if not exists idx_asset_assets_status
    on asset.assets(status);

create index if not exists idx_asset_assets_workflow_state
    on asset.assets(workflow_state);

create index if not exists idx_asset_assets_created_at
    on asset.assets(created_at desc);

create index if not exists idx_asset_assets_updated_at
    on asset.assets(updated_at desc);

create index if not exists idx_asset_assets_uploader_id
    on asset.assets(uploader_id);

create index if not exists idx_asset_assets_metadata_gin
    on asset.assets using gin (metadata);

create index if not exists idx_asset_assets_technical_metadata_gin
    on asset.assets using gin (technical_metadata);

create index if not exists idx_asset_assets_title_trgm
    on asset.assets using gin (title gin_trgm_ops);

create index if not exists idx_asset_asset_tags_tag
    on asset.asset_tags(tag);

create index if not exists idx_asset_asset_files_asset_id
    on asset.asset_files(asset_id);

create index if not exists idx_asset_asset_files_file_role
    on asset.asset_files(file_role);

create index if not exists idx_asset_asset_versions_asset_id
    on asset.asset_versions(asset_id);

create index if not exists idx_asset_processing_jobs_asset_id
    on asset.processing_jobs(asset_id);

create index if not exists idx_asset_processing_jobs_status
    on asset.processing_jobs(status);

create index if not exists idx_asset_processing_jobs_status_type
    on asset.processing_jobs(status, job_type);

create index if not exists idx_asset_processing_jobs_schedulable
    on asset.processing_jobs(status, scheduled_at)
    where status in ('pending', 'queued');

create index if not exists idx_asset_workflow_transitions_asset_id
    on asset.workflow_transitions(asset_id);

create index if not exists idx_asset_workflow_transitions_created_at
    on asset.workflow_transitions(created_at desc);

create index if not exists idx_asset_outbox_unpublished
    on asset.asset_outbox(created_at)
    where published_at is null;

-- =========================================================
-- TRANSCODING SCHEMA
-- =========================================================

create table if not exists transcoding.processing_tasks (
    id uuid primary key default gen_random_uuid(),
    external_job_id uuid not null,
    asset_id uuid not null,
    task_type text not null,
    status text not null,
    input_bucket text not null,
    input_object_key text not null,
    profile text,
    payload jsonb not null default '{}'::jsonb,
    attempt_count int not null default 0,
    worker_id text,
    started_at timestamptz,
    finished_at timestamptz,
    error_message text,
    created_at timestamptz not null default now(),

    constraint uq_transcoding_processing_tasks_external_job
        unique (external_job_id),

    constraint chk_transcoding_processing_tasks_task_type
        check (task_type in ('probe', 'proxy', 'hls', 'thumbnails')),

    constraint chk_transcoding_processing_tasks_status
        check (status in ('accepted', 'running', 'completed', 'failed')),

    constraint chk_transcoding_processing_tasks_attempt_count
        check (attempt_count >= 0),

    constraint chk_transcoding_processing_tasks_payload_object
        check (jsonb_typeof(payload) = 'object'),

    constraint chk_transcoding_processing_tasks_finished_at
        check (
            (status in ('completed', 'failed') and finished_at is not null)
            or
            (status not in ('completed', 'failed'))
        )
);

create table if not exists transcoding.probe_results (
    id bigserial primary key,
    task_id uuid not null references transcoding.processing_tasks(id) on delete cascade,
    asset_id uuid not null,
    container_name text,
    format_name text,
    duration_ms bigint,
    bitrate bigint,
    size_bytes bigint,
    video_streams jsonb not null default '[]'::jsonb,
    audio_streams jsonb not null default '[]'::jsonb,
    raw_output jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint uq_transcoding_probe_results_task
        unique (task_id),

    constraint chk_transcoding_probe_results_duration_ms
        check (duration_ms is null or duration_ms >= 0),

    constraint chk_transcoding_probe_results_bitrate
        check (bitrate is null or bitrate >= 0),

    constraint chk_transcoding_probe_results_size_bytes
        check (size_bytes is null or size_bytes >= 0),

    constraint chk_transcoding_probe_results_video_streams_array
        check (jsonb_typeof(video_streams) = 'array'),

    constraint chk_transcoding_probe_results_audio_streams_array
        check (jsonb_typeof(audio_streams) = 'array'),

    constraint chk_transcoding_probe_results_raw_output_object
        check (jsonb_typeof(raw_output) = 'object')
);

create table if not exists transcoding.transcode_outputs (
    id uuid primary key default gen_random_uuid(),
    task_id uuid not null references transcoding.processing_tasks(id) on delete cascade,
    asset_id uuid not null,
    output_type text not null,
    profile text,
    bucket text not null,
    object_key text not null,
    mime_type text,
    size_bytes bigint,
    width int,
    height int,
    bitrate bigint,
    duration_ms bigint,
    checksum text,
    metadata jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint chk_transcoding_transcode_outputs_output_type
        check (output_type in ('proxy_mp4', 'hls_manifest', 'thumbnail', 'poster')),

    constraint chk_transcoding_transcode_outputs_size_bytes
        check (size_bytes is null or size_bytes >= 0),

    constraint chk_transcoding_transcode_outputs_width
        check (width is null or width > 0),

    constraint chk_transcoding_transcode_outputs_height
        check (height is null or height > 0),

    constraint chk_transcoding_transcode_outputs_bitrate
        check (bitrate is null or bitrate >= 0),

    constraint chk_transcoding_transcode_outputs_duration_ms
        check (duration_ms is null or duration_ms >= 0),

    constraint chk_transcoding_transcode_outputs_metadata_object
        check (jsonb_typeof(metadata) = 'object')
);

create table if not exists transcoding.task_events (
    id bigserial primary key,
    task_id uuid not null references transcoding.processing_tasks(id) on delete cascade,
    event_type text not null,
    payload jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),

    constraint chk_transcoding_task_events_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create table if not exists transcoding.transcoding_outbox (
    id bigserial primary key,
    aggregate_type text not null,
    aggregate_id uuid not null,
    event_type text not null,
    payload jsonb not null,
    created_at timestamptz not null default now(),
    published_at timestamptz,

    constraint chk_transcoding_outbox_payload_object
        check (jsonb_typeof(payload) = 'object')
);

create index if not exists idx_transcoding_processing_tasks_asset_id
    on transcoding.processing_tasks(asset_id);

create index if not exists idx_transcoding_processing_tasks_status
    on transcoding.processing_tasks(status);

create index if not exists idx_transcoding_processing_tasks_type_status
    on transcoding.processing_tasks(task_type, status);

create index if not exists idx_transcoding_processing_tasks_created_at
    on transcoding.processing_tasks(created_at desc);

create index if not exists idx_transcoding_probe_results_asset_id
    on transcoding.probe_results(asset_id);

create index if not exists idx_transcoding_transcode_outputs_asset_id
    on transcoding.transcode_outputs(asset_id);

create index if not exists idx_transcoding_transcode_outputs_task_id
    on transcoding.transcode_outputs(task_id);

create index if not exists idx_transcoding_transcode_outputs_output_type
    on transcoding.transcode_outputs(output_type);

create index if not exists idx_transcoding_task_events_task_id
    on transcoding.task_events(task_id);

create index if not exists idx_transcoding_task_events_created_at
    on transcoding.task_events(created_at desc);

create index if not exists idx_transcoding_outbox_unpublished
    on transcoding.transcoding_outbox(created_at)
    where published_at is null;

-- =========================================================
-- OPTIONAL COMMENTS
-- =========================================================

comment on schema ingest is 'Upload sessions, multipart state, upload outbox';
comment on schema asset is 'Assets, metadata, orchestration jobs, derived files, outbox';
comment on schema transcoding is 'Media processing execution, probe results, produced outputs, outbox';

comment on table ingest.upload_sessions is 'Logical upload session for original file';
comment on table asset.assets is 'Main business entity for MAM asset';
comment on table asset.processing_jobs is 'Orchestrator job table';
comment on table transcoding.processing_tasks is 'Execution task in transcoding service';

-- =========================================================
-- END
-- =========================================================
