package contracts

type InitUploadResponse struct {
	UploadId      string `json:"uploadId"`
	AssetId       string `json:"assetId"`
	ChunkSize     int    `json:"chunkSize"`
	TotalParts    int    `json:"totalParts"`
	UploadedParts []int  `json:"uploadedParts"`
}

type GetUploadSessionResponse struct {
	UploadId      string `json:"uploadId"`
	AssetId       string `json:"assetId"`
	FileName      string `json:"fileName"`
	FileSize      int64  `json:"fileSize"`
	ChunkSize     int    `json:"chunkSize"`
	TotalParts    int    `json:"totalParts"`
	UploadedParts []int  `json:"uploadedParts"`
	Status        string `json:"status"`
}

type UploadPartResponse struct {
	UploadId   string `json:"uploadId"`
	PartNumber int    `json:"partNumber"`
	Etag       string `json:"etag"`
	Uploaded   bool   `json:"uploaded"`
}

type CompleteUploadResponse struct {
	UploadId string `json:"uploadId"`
	AssetId  string `json:"assetId"`
	Status   string `json:"status"`
}

type AssetStatusResponse struct {
	AssetId  string `json:"assetId"`
	UploadId string `json:"uploadId,omitempty"`
	Status   string `json:"status"`
}
