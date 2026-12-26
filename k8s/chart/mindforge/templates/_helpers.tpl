{{- define "mindforge.image" -}}
{{- $reg := .root.Values.image.registry -}}
{{- $o := index (.root.Values.image.overrides | default dict) .name -}}
{{- if $o }}{{ $o }}
{{- else -}}
{{- if $reg }}{{ $reg }}/{{ end }}mindforge-{{ .name }}:{{ .root.Values.image.tag }}
{{- end -}}
{{- end -}}

{{/* app.kubernetes.io/version value: label values cannot contain "+". */}}
{{- define "mindforge.versionLabel" -}}
{{- .Values.build.version | default .Values.image.tag | toString | replace "+" "_" | trunc 63 | trimSuffix "_" | quote -}}
{{- end -}}

{{- define "mindforge.domain" -}}
{{- required "domain is required (set it in values-<env>.yaml or --set domain=...)" .Values.domain -}}
{{- end -}}

{{/* Rolls pods when the ConfigMap or Secret content changes. */}}
{{- define "mindforge.rollAnnotations" -}}
checksum/config: {{ include (print $.Template.BasePath "/configmap.yaml") . | sha256sum }}
checksum/secret: {{ .Values.secret.checksum | quote }}
{{- end -}}

{{/* Stateful services read env only from the Secret, so only a secret change should restart them. Rolling on the
config checksum (which embeds the build version/commit) restarted postgres, redis and minio on every deploy. */}}
{{- define "mindforge.secretRollAnnotations" -}}
checksum/secret: {{ .Values.secret.checksum | quote }}
{{- end -}}

{{/* Lets a Go client verify the in-cluster Postgres and Redis (templates/datastore-tls.yaml). */}}
{{- define "mindforge.datastoreCAVolume" -}}
- name: datastore-ca
  secret:
    secretName: datastore-ca
    items: [{ key: ca.crt, path: ca.crt }]
{{- end -}}
{{- define "mindforge.datastoreCAMount" -}}
- { name: datastore-ca, mountPath: /etc/mindforge-ca, readOnly: true }
{{- end -}}
{{- define "mindforge.datastoreCAEnv" -}}
- { name: SSL_CERT_DIR, value: /etc/mindforge-ca }
{{- end -}}

{{/* For official images whose entrypoint starts as root, fixes the owner of the data directory and then switches to an
unprivileged user (postgres, redis): only the capabilities that takes, and none are left after the switch. */}}
{{- define "mindforge.dropsRootSecurityContext" -}}
allowPrivilegeEscalation: false
capabilities:
  drop: ["ALL"]
  add: ["CHOWN", "DAC_OVERRIDE", "FOWNER", "SETGID", "SETUID"]
seccompProfile:
  type: RuntimeDefault
{{- end -}}

{{- define "mindforge.previewDomain" -}}
labs.{{ include "mindforge.domain" . }}
{{- end -}}

{{/* Browser-facing hostname: the tunnel's public host when published, else the cluster-local domain. */}}
{{- define "mindforge.publicDomain" -}}
{{- .Values.public.host | default (include "mindforge.domain" .) -}}
{{- end -}}
