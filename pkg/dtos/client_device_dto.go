package dtos

type ClientDeviceInfo struct {
	ID             string `json:"id"`
	IP             string `json:"ip"`
	UserAgent      string `json:"userAgent"`
	Referer        string `json:"referer"`
	AcceptLanguage string `json:"acceptLanguage"`
	ContentType    string `json:"contentType"`
	Origin         string `json:"origin"`
	Host           string `json:"host"`
}
