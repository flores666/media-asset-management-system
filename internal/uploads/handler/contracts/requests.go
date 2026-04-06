package contracts

type InitUploadRequest struct {
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
	ContentType string `json:"contentType"`
	ChunkSize   int    `json:"chunkSize"`
}

type CompleteUploadRequest struct {
	Parts []CompleteUploadPart `json:"parts"`
}

type CompleteUploadPart struct {
	PartNumber int    `json:"partNumber"`
	Etag       string `json:"etag"`
}
