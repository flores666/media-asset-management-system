package contracts

type StartTaskResponse struct {
	TaskID        string `json:"taskId"`
	ExternalJobID string `json:"externalJobId"`
	AssetID       string `json:"assetId"`
	TaskType      string `json:"taskType"`
	Status        string `json:"status"`
}

type GetTaskResponse struct {
	TaskID         string   `json:"taskId"`
	ExternalJobID  string   `json:"externalJobId"`
	AssetID        string   `json:"assetId"`
	TaskType       string   `json:"taskType"`
	Status         string   `json:"status"`
	InputBucket    string   `json:"inputBucket"`
	InputObjectKey string   `json:"inputObjectKey"`
	Profile        string   `json:"profile,omitempty"`
	Outputs        []Output `json:"outputs,omitempty"`
	ErrorMessage   string   `json:"errorMessage,omitempty"`
}

type Output struct {
	ID         string `json:"id"`
	OutputType string `json:"outputType"`
	Bucket     string `json:"bucket"`
	ObjectKey  string `json:"objectKey"`
	MimeType   string `json:"mimeType,omitempty"`
	SizeBytes  int64  `json:"sizeBytes,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	Bitrate    int64  `json:"bitrate,omitempty"`
	DurationMs int64  `json:"durationMs,omitempty"`
}

type CompleteTaskResponse struct {
	TaskID  string `json:"taskId"`
	Status  string `json:"status"`
	AssetID string `json:"assetId"`
}
