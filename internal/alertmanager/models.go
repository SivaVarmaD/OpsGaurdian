package alertmanager

type WebhookPayload struct {
	Version           string  `json:"version"`
	GroupKey          string  `json:"groupKey"`
	Status            string  `json:"status"`
	Receiver          string  `json:"receiver"`
	GroupLabels       Labels  `json:"groupLabels"`
	CommonLabels      Labels  `json:"commonLabels"`
	CommonAnnotations Labels  `json:"commonAnnotations"`
	Alerts            []Alert `json:"alerts"`
}

type Alert struct {
	Status       string  `json:"status"`
	Labels       Labels  `json:"labels"`
	Annotations  Labels  `json:"annotations"`
	StartsAt     string  `json:"startsAt"`
	EndsAt       string  `json:"endsAt"`
	GeneratorURL string  `json:"generatorURL"`
}

type Labels map[string]string