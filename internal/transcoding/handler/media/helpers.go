package media

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

func ptr[T any](v T) *T {
	return &v
}

func ptr32(v int32) *int32 {
	return &v
}

func ptr64(v int64) *int64 {
	return &v
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func buildDerivedObjectKey(inputObjectKey, group, fileName string) string {
	base := strings.TrimSuffix(inputObjectKey, filepath.Ext(inputObjectKey))
	return filepath.ToSlash(filepath.Join(base+"_derived", group, fileName))
}

func detectProducedOutputType(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.HasSuffix(l, ".m3u8"):
		return "hls_manifest"
	case strings.HasSuffix(l, ".mpd"):
		return "dash_manifest"
	case strings.HasSuffix(l, ".jpg"), strings.HasSuffix(l, ".jpeg"):
		if strings.Contains(l, "poster") {
			return "poster"
		}
		return "thumbnail"
	default:
		return "stream_segment"
	}
}

func detectHLSContentType(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.HasSuffix(l, ".m3u8"):
		return "application/vnd.apple.mpegurl"
	case strings.HasSuffix(l, ".m4s"), strings.HasSuffix(l, ".mp4"):
		return "video/mp4"
	case strings.HasSuffix(l, ".ts"):
		return "video/mp2t"
	default:
		return "application/octet-stream"
	}
}

func detectDASHContentType(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.HasSuffix(l, ".mpd"):
		return "application/dash+xml"
	case strings.HasSuffix(l, ".m4s"), strings.HasSuffix(l, ".mp4"):
		return "video/mp4"
	default:
		return "application/octet-stream"
	}
}
