{{/*
Helpers for the generic Go service chart. One release is one service in one
environment (for example order-staging), so the release name is unique and
names the resources. serviceName names the service itself.
*/}}
{{- define "sarmiz.name" -}}
{{- required "serviceName is required (set it in the values file)" .Values.serviceName | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "sarmiz.fullname" -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
The image reference. The tag must be a git SHA; rendering fails without it
so a forgotten tag never becomes ":latest" or an empty tag.
*/}}
{{- define "sarmiz.image" -}}
{{- required "image.repository is required (set it in the values file)" .Values.image.repository -}}:{{- required "image.tag must be a git SHA (CI sets it at deploy time, never latest)" .Values.image.tag -}}
{{- end -}}

{{/*
The DATABASE_URL env var, taken from the Kubernetes secret named in the
values file. Only the secret name lives in Git.
*/}}
{{- define "sarmiz.databaseEnv" -}}
- name: DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ required "database.secretName is required when database.enabled is true" .Values.database.secretName }}
      key: {{ .Values.database.secretKey }}
{{- end -}}

{{- define "sarmiz.labels" -}}
app.kubernetes.io/name: {{ include "sarmiz.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Values.image.tag | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end -}}

{{- define "sarmiz.selectorLabels" -}}
app.kubernetes.io/name: {{ include "sarmiz.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}