package qeetlogs

import "os"

// DetectDefaults reads well-known environment variables into a LogRecord whose
// set fields are stamped onto every event a BufferedIngester sends (unless the
// event already sets that field). This is the zero-config enrichment promise
// (PRD Module 04.3): service, environment, deploy, and Kubernetes metadata are
// picked up from the runtime with no wiring, matching the enrichment columns the
// gateway harvests server-side.
//
// The first set variable in each group wins:
//
//	service        QEET_LOGS_SERVICE, OTEL_SERVICE_NAME, SERVICE_NAME
//	environment    QEET_LOGS_ENV, ENVIRONMENT, DEPLOY_ENV
//	git_sha        GIT_SHA, GIT_COMMIT, SOURCE_VERSION
//	deploy_id      DEPLOY_ID, RENDER_SERVICE_ID
//	pr_number      PR_NUMBER
//	k8s_namespace  K8S_NAMESPACE, POD_NAMESPACE
//	k8s_pod        K8S_POD, POD_NAME, HOSTNAME
//	k8s_node       K8S_NODE, NODE_NAME
func DetectDefaults() LogRecord {
	return LogRecord{
		Service:      firstEnv("QEET_LOGS_SERVICE", "OTEL_SERVICE_NAME", "SERVICE_NAME"),
		Environment:  firstEnv("QEET_LOGS_ENV", "ENVIRONMENT", "DEPLOY_ENV"),
		GitSHA:       firstEnv("GIT_SHA", "GIT_COMMIT", "SOURCE_VERSION"),
		DeployID:     firstEnv("DEPLOY_ID", "RENDER_SERVICE_ID"),
		PRNumber:     firstEnv("PR_NUMBER"),
		K8sNamespace: firstEnv("K8S_NAMESPACE", "POD_NAMESPACE"),
		K8sPod:       firstEnv("K8S_POD", "POD_NAME", "HOSTNAME"),
		K8sNode:      firstEnv("K8S_NODE", "NODE_NAME"),
	}
}

// applyDefaults fills empty fields of r from d. Values the caller set explicitly
// are never overwritten.
func applyDefaults(r *LogRecord, d LogRecord) {
	set := func(dst *string, def string) {
		if *dst == "" && def != "" {
			*dst = def
		}
	}
	set(&r.Service, d.Service)
	set(&r.Environment, d.Environment)
	set(&r.GitSHA, d.GitSHA)
	set(&r.DeployID, d.DeployID)
	set(&r.PRNumber, d.PRNumber)
	set(&r.K8sNamespace, d.K8sNamespace)
	set(&r.K8sPod, d.K8sPod)
	set(&r.K8sNode, d.K8sNode)
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
