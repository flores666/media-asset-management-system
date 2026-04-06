package contracts

type StartTaskRequest struct {
	ExternalJobID  string `json:"externalJobId"`
	AssetID        string `json:"assetId"`
	TaskType       string `json:"taskType"` // probe, proxy, hls, thumbnails
	InputBucket    string `json:"inputBucket"`
	InputObjectKey string `json:"inputObjectKey"`
	Profile        string `json:"profile,omitempty"`
	Payload        []byte `json:"payload,omitempty"`
}
