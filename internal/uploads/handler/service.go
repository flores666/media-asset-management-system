package upload

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"media-asset-management-system/internal/uploads/handler/contracts"
	"media-asset-management-system/internal/uploads/handler/storage"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UploadService interface {
	InitUpload(request *contracts.InitUploadRequest) (*contracts.InitUploadResponse, error)
	GetUpload(uploadID string) (*contracts.GetUploadSessionResponse, error)
	UploadPart(uploadID string, partNumber int, body []byte) (*contracts.UploadPartResponse, error)
	CompleteUpload(uploadID string, request *contracts.CompleteUploadRequest) (*contracts.CompleteUploadResponse, error)
	GetAssetStatus(assetID string) (*contracts.AssetStatusResponse, error)
}

const defaultBucket = "media-assets"

type uploadService struct {
	storage storage.Storage
}

func NewUploadService(s storage.Storage) UploadService {
	return &uploadService{
		storage: s,
	}
}

func (u *uploadService) InitUpload(request *contracts.InitUploadRequest) (*contracts.InitUploadResponse, error) {
	if err := ValidateInitUploadRequest(request); err != nil {
		return nil, err
	}

	assetID := uuid.New()
	uploadID := uuid.New()

	expectedSize := request.FileSize
	contentType := strings.TrimSpace(request.ContentType)
	objectKey := buildObjectKey(assetID.String(), uploadID.String(), request.FileName)

	session := &storage.UploadSession{
		ID:                uploadID,
		AssetID:           assetID,
		UploadType:        storage.UploadTypeMultipart,
		Status:            storage.UploadSessionStatusCreated,
		Bucket:            defaultBucket,
		ObjectKey:         objectKey,
		OriginalFilename:  request.FileName,
		ContentType:       stringPtrOrNil(contentType),
		ExpectedSizeBytes: &expectedSize,
		UploadedSizeBytes: 0,
		StartedAt:         time.Now().UTC(),
	}

	if err := u.storage.CreateUpload(session); err != nil {
		return nil, err
	}

	totalParts := calcTotalParts(request.FileSize, request.ChunkSize)

	return &contracts.InitUploadResponse{
		UploadId:      uploadID.String(),
		AssetId:       assetID.String(),
		ChunkSize:     request.ChunkSize,
		TotalParts:    totalParts,
		UploadedParts: []int{},
	}, nil
}

func (u *uploadService) GetUpload(uploadID string) (*contracts.GetUploadSessionResponse, error) {
	uid, err := uuid.Parse(uploadID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid uploadId", ErrInvalidRequest)
	}

	session, err := u.storage.GetUploadByID(uid)
	if err != nil || session == nil {
		return nil, ErrUploadNotFound
	}

	parts, err := u.storage.GetUploadParts(uid)
	if err != nil {
		return nil, err
	}

	chunkSize := deriveChunkSize(session, parts)
	totalParts := calcTotalParts(derefInt64(session.ExpectedSizeBytes), chunkSize)

	return &contracts.GetUploadSessionResponse{
		UploadId:      session.ID.String(),
		AssetId:       session.AssetID.String(),
		FileName:      session.OriginalFilename,
		FileSize:      derefInt64(session.ExpectedSizeBytes),
		ChunkSize:     chunkSize,
		TotalParts:    totalParts,
		UploadedParts: collectUploadedParts(parts),
		Status:        string(session.Status),
	}, nil
}

func (u *uploadService) UploadPart(uploadID string, partNumber int, body []byte) (*contracts.UploadPartResponse, error) {
	uid, err := uuid.Parse(uploadID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid uploadId", ErrInvalidRequest)
	}

	if partNumber <= 0 {
		return nil, ErrPartOutOfRange
	}

	session, err := u.storage.GetUploadByID(uid)
	if err != nil || session == nil {
		return nil, ErrUploadNotFound
	}

	if session.Status == storage.UploadSessionStatusCompleted ||
		session.Status == storage.UploadSessionStatusAborted ||
		session.Status == storage.UploadSessionStatusFailed {
		return nil, ErrInvalidUploadState
	}

	if len(body) == 0 {
		return nil, fmt.Errorf("%w: empty part body", ErrInvalidRequest)
	}

	etag := calcMD5(body)

	part := &storage.UploadPart{
		UploadSessionID: session.ID,
		PartNumber:      int32(partNumber),
		ETag:            &etag,
		SizeBytes:       int64(len(body)),
		Status:          storage.UploadPartStatusUploaded,
		UploadedAt:      time.Now().UTC(),
	}

	if err := u.storage.UpsertUploadPart(part); err != nil {
		return nil, err
	}

	return &contracts.UploadPartResponse{
		UploadId:   session.ID.String(),
		PartNumber: partNumber,
		Etag:       etag,
		Uploaded:   true,
	}, nil
}

func (u *uploadService) CompleteUpload(uploadID string, request *contracts.CompleteUploadRequest) (*contracts.CompleteUploadResponse, error) {
	if err := ValidateCompleteUploadRequest(request); err != nil {
		return nil, err
	}

	uid, err := uuid.Parse(uploadID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid uploadId", ErrInvalidRequest)
	}

	session, err := u.storage.GetUploadByID(uid)
	if err != nil || session == nil {
		return nil, ErrUploadNotFound
	}

	if session.Status == storage.UploadSessionStatusCompleted {
		return &contracts.CompleteUploadResponse{
			UploadId: session.ID.String(),
			AssetId:  session.AssetID.String(),
			Status:   string(session.Status),
		}, nil
	}

	parts, err := u.storage.GetUploadParts(uid)
	if err != nil {
		return nil, err
	}

	if err := validateCompletionAgainstUploaded(parts, request); err != nil {
		return nil, err
	}

	// transaction + kafka
	if err := u.storage.MarkUploadCompleted(uid); err != nil {
		return nil, err
	}

	payload, _ := json.Marshal(map[string]any{
		"uploadId": session.ID.String(),
		"assetId":  session.AssetID.String(),
		"status":   storage.UploadSessionStatusCompleted,
	})

	_ = u.storage.CreateUploadOutbox(&storage.UploadOutbox{
		AggregateType: "upload_session",
		AggregateID:   session.ID,
		EventType:     "upload.completed",
		Payload:       payload,
		CreatedAt:     time.Now().UTC(),
	})

	return &contracts.CompleteUploadResponse{
		UploadId: session.ID.String(),
		AssetId:  session.AssetID.String(),
		Status:   string(storage.UploadSessionStatusCompleted),
	}, nil
}

func (u *uploadService) GetAssetStatus(assetID string) (*contracts.AssetStatusResponse, error) {
	aid, err := uuid.Parse(assetID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid assetId", ErrInvalidRequest)
	}

	session, err := u.storage.GetUploadByAssetID(aid)
	if err != nil || session == nil {
		return nil, ErrAssetNotFound
	}

	return &contracts.AssetStatusResponse{
		AssetId:  session.AssetID.String(),
		UploadId: session.ID.String(),
		Status:   string(session.Status),
	}, nil
}

func buildObjectKey(assetID, uploadID, fileName string) string {
	ext := filepath.Ext(fileName)
	base := strings.TrimSuffix(filepath.Base(fileName), ext)
	base = sanitizeFileName(base)

	if ext == "" {
		return fmt.Sprintf("assets/%s/uploads/%s/%s", assetID, uploadID, base)
	}

	return fmt.Sprintf("assets/%s/uploads/%s/%s%s", assetID, uploadID, base, ext)
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	if name == "" {
		return "file"
	}
	return name
}

func calcTotalParts(fileSize int64, chunkSize int) int {
	if fileSize <= 0 || chunkSize <= 0 {
		return 0
	}
	return int(math.Ceil(float64(fileSize) / float64(chunkSize)))
}

func collectUploadedParts(parts []storage.UploadPart) []int {
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		if p.Status == storage.UploadPartStatusUploaded || p.Status == storage.UploadPartStatusConfirmed {
			result = append(result, int(p.PartNumber))
		}
	}
	sort.Ints(result)
	return result
}

func deriveChunkSize(session *storage.UploadSession, parts []storage.UploadPart) int {
	if len(parts) == 0 {
		return DefaultChunkSize
	}
	return int(parts[0].SizeBytes)
}

func validateCompletionAgainstUploaded(uploaded []storage.UploadPart, request *contracts.CompleteUploadRequest) error {
	if len(uploaded) != len(request.Parts) {
		return ErrPartMismatch
	}

	uploadedMap := make(map[int]string, len(uploaded))
	for _, p := range uploaded {
		if p.ETag == nil {
			return ErrPartMismatch
		}
		uploadedMap[int(p.PartNumber)] = *p.ETag
	}

	for _, reqPart := range request.Parts {
		etag, ok := uploadedMap[reqPart.PartNumber]
		if !ok {
			return ErrPartMismatch
		}
		if etag != reqPart.Etag {
			return ErrPartMismatch
		}
	}

	return nil
}

func calcMD5(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

func stringPtrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}
