{{- define "billing-service.fullname" -}}
billing-service
{{- end -}}

{{- define "billing-service.labels" -}}
app.kubernetes.io/name: {{ include "billing-service.fullname" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}
