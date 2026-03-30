package contracts

type InitUploadResponse struct {
	UploadId      string
	AssetId       string
	ChunkSize     int
	TotalParts    int
	UploadedParts []int
}

type GetUploadSessionResponse struct {
	UploadId      string
	AssetId       string
	FileName      string
	FileSize      int64
	ChunkSize     int
	TotalParts    int
	UploadedParts []int
	Status        string
}

type UploadPartResponse struct {
	UploadId   string
	PartNumber int
	Etag       string
	Uploaded   bool
}

type CompleteUploadResponse struct {
	UploadId string
	AssetId  string
	Status   string
}
