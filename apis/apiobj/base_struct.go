package apiobj

type BaseRequest struct {
	Cmd     string `json:"cmd"`
	Env     string `json:"env,omitempty"`
	Version string `json:"version,omitempty"`
}

type BaseResponse struct {
	Code        uint32                 `json:"code"`
	Message     string                 `json:"message,omitempty"`
	MessageData map[string]interface{} `json:"-"`
	Env         string                 `json:"env,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
}

type QueryRequest struct {
	BaseRequest
	Request PageQuery
}

type DetailIdRequest struct {
	BaseRequest
	Request struct {
		ID uint `json:"id"`
	}
}

type DetailNameRequest struct {
	BaseRequest
	Request struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
}