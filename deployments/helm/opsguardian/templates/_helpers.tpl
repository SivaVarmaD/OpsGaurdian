{{- define "opsguardian.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end }}

{{- define "opsguardian.fullname" -}}
{{- printf "%s-%s" .Release.Name (include "opsguardian.name" .) | trunc 63 | trimSuffix "-" -}}
{{- end }}

{{- define "opsguardian.labels" -}}
app.kubernetes.io/name: {{ include "opsguardian.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}
