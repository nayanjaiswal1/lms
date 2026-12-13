package labs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
	utilexec "k8s.io/client-go/util/exec"
	"k8s.io/client-go/util/retry"
)

const (
	podPollInterval = 500 * time.Millisecond

	podDeadlineGrace = 30 * time.Minute

	sessionPodDeadline = 2*MaxSessionDurationCap*time.Minute + podDeadlineGrace

	warmPodDeadline = warmReadyMaxAge + sessionPodDeadline
)

var apiRetryBackoff = wait.Backoff{Steps: 4, Duration: time.Second, Factor: 2, Jitter: 0.2}

func isTransientAPIError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if apierrors.IsServerTimeout(err) || apierrors.IsTimeout(err) || apierrors.IsTooManyRequests(err) ||
		apierrors.IsServiceUnavailable(err) || apierrors.IsInternalError(err) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

type KubernetesContainerService struct {
	clientset  kubernetes.Interface
	restConfig *rest.Config
	namespace  string

	profiles map[string]ImageProfile

	registry string

	validationRequests RequestPct

	sessionRequests RequestPct

	sessionUnschedulableGrace time.Duration

	unschedulableGrace time.Duration
}

type RequestPct struct{ CPU, Memory int }

var FullRequests = RequestPct{CPU: 100, Memory: 100}

func NewKubernetesContainerService(namespace string, profiles map[string]ImageProfile, registry string, validationRequests, sessionRequests RequestPct, unschedulableGrace, sessionUnschedulableGrace time.Duration) (*KubernetesContainerService, error) {
	restConfig, err := loadRestConfig()
	if err != nil {
		return nil, fmt.Errorf("labs.NewKubernetesContainerService: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("labs.NewKubernetesContainerService: build clientset: %w", err)
	}
	if profiles == nil {
		profiles = map[string]ImageProfile{}
	}
	return &KubernetesContainerService{
		clientset: clientset, restConfig: restConfig, namespace: namespace,
		profiles: profiles, registry: registry, validationRequests: validationRequests, sessionRequests: sessionRequests, unschedulableGrace: unschedulableGrace, sessionUnschedulableGrace: sessionUnschedulableGrace,
	}, nil
}

func (k *KubernetesContainerService) sessionReq() RequestPct {
	if k.sessionRequests == (RequestPct{}) {
		return FullRequests
	}
	return k.sessionRequests
}

func loadRestConfig() (*rest.Config, error) {
	if cfg, err := rest.InClusterConfig(); err == nil {
		return cfg, nil
	}
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("no in-cluster config and no usable kubeconfig (checked $KUBECONFIG and ~/.kube/config): %w", err)
	}
	return cfg, nil
}

func (k *KubernetesContainerService) Classify(image string) ImageProfile {
	return k.profiles[image]
}

func (k *KubernetesContainerService) Start(ctx context.Context, sessionID string, resetCount int, image string) (containerID, containerHost string, err error) {
	name := fmt.Sprintf("mindforge-lab-%s-%d", sessionID, resetCount)
	return k.startPod(ctx, name, map[string]string{"app": "mindforge-lab", "session-id": sessionID}, image, k.sessionReq(), k.sessionUnschedulableGrace, sessionPodDeadline)
}

func (k *KubernetesContainerService) StartWarm(ctx context.Context, warmID string, image string) (containerID, containerHost string, err error) {
	return k.startPod(ctx, WarmContainerNamePrefix+warmID, map[string]string{"app": "mindforge-lab-warm", "warm-id": warmID}, image, k.sessionReq(), 0, warmPodDeadline)
}

func (k *KubernetesContainerService) StartValidation(ctx context.Context, id string, image string) (containerID, containerHost string, err error) {
	return k.startPod(ctx, ValidationContainerNamePrefix+id, map[string]string{"app": "mindforge-lab-validate", "validate-id": id}, image, k.validationRequests, k.unschedulableGrace, 0)
}

func (k *KubernetesContainerService) ExecSetup(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return k.execWithStdin(ctx, containerID, script, nil, timeoutSec)
}

func (k *KubernetesContainerService) pullPolicy() corev1.PullPolicy {
	if k.registry != "" {
		return corev1.PullAlways
	}
	return ""
}

func (k *KubernetesContainerService) qualifyImage(image string) string {
	if k.registry == "" {
		return image
	}
	return k.registry + "/" + image
}

func (k *KubernetesContainerService) startPod(ctx context.Context, name string, labels map[string]string, image string, requests RequestPct, unschedulableGrace, deadline time.Duration) (containerID, containerHost string, err error) {
	profile := k.Classify(image)

	if requiresRuntimeClass(profile) {
		return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: image %q uses profile %q which requires a Kubernetes RuntimeClassName but none is configured (LABS_NESTED_DOCKER_RUNTIME_CLASS unset?)", image, profile.Name)
	}

	cpuStr, memMB := ContainerCPU, ContainerMemoryMB
	if profile.CPU != "" {
		cpuStr = profile.CPU
	}
	if profile.MemoryMB != 0 {
		memMB = profile.MemoryMB
	}
	cpuQty, err := resource.ParseQuantity(cpuStr)
	if err != nil {
		return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: parse cpu quantity: %w", err)
	}
	memQty, err := resource.ParseQuantity(fmt.Sprintf("%dMi", memMB))
	if err != nil {
		return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: parse memory quantity: %w", err)
	}

	podLabels := make(map[string]string, len(labels)+1)
	for lk, lv := range labels {
		podLabels[lk] = lv
	}
	if profile.K8sInternetEgress {
		podLabels[K8sEgressLabel] = K8sEgressInternet
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: k.namespace,
			Labels:    podLabels,
		},
		Spec: corev1.PodSpec{
			RestartPolicy:                corev1.RestartPolicyNever,
			AutomountServiceAccountToken: boolPtr(false),
			Containers: []corev1.Container{{
				Name:  "sandbox",
				Image: k.qualifyImage(image),

				ImagePullPolicy: k.pullPolicy(),
				Resources:       podResources(cpuQty, memQty, requests),
				SecurityContext: &corev1.SecurityContext{
					Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
					AllowPrivilegeEscalation: boolPtr(false),
					SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
				},
			}},
		},
	}
	if deadline > 0 {
		pod.Spec.ActiveDeadlineSeconds = int64Ptr(int64(deadline / time.Second))
	}
	if !profile.Elevated {
		pod.Spec.Containers[0].SecurityContext.RunAsNonRoot = boolPtr(true)
		pod.Spec.Containers[0].SecurityContext.RunAsUser = int64Ptr(LabUserUID)
	}
	if profile.K8sRuntimeClass != "" {
		pod.Spec.RuntimeClassName = &profile.K8sRuntimeClass
		if profile.K8sRuntimeClass == "sysbox-runc" {
			pod.Spec.HostUsers = boolPtr(false)
		}
	}
	if profile.K8sExtraVolume {
		diskGB := profile.K8sExtraVolumeSizeGB
		if diskGB == 0 {
			diskGB = NestedContainerDiskGB
		}
		diskQty, err := resource.ParseQuantity(fmt.Sprintf("%dGi", diskGB))
		if err != nil {
			return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: parse disk quantity: %w", err)
		}

		pod.Spec.Volumes = append(pod.Spec.Volumes, corev1.Volume{
			Name: "docker-lib",
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &diskQty},
			},
		})
		pod.Spec.Containers[0].VolumeMounts = append(pod.Spec.Containers[0].VolumeMounts, corev1.VolumeMount{
			Name: "docker-lib", MountPath: "/var/lib/docker",
		})
		pod.Spec.Containers[0].Resources.Requests[corev1.ResourceEphemeralStorage] = diskQty
		pod.Spec.Containers[0].Resources.Limits[corev1.ResourceEphemeralStorage] = diskQty
	}

	created, err := k.createPod(ctx, pod)
	if err != nil {
		return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: %w", err)
	}
	containerID = created.Name

	podIP, err := k.waitForRunning(ctx, containerID, unschedulableGrace)
	if err != nil {
		_ = k.Kill(context.Background(), containerID)
		return "", "", fmt.Errorf("labs.KubernetesContainerService.Start: wait for running: %w", err)
	}

	containerHost = fmt.Sprintf("%s:7681", podIP)
	return containerID, containerHost, nil
}

func (k *KubernetesContainerService) createPod(ctx context.Context, pod *corev1.Pod) (*corev1.Pod, error) {
	pods := k.clientset.CoreV1().Pods(k.namespace)
	create := func() (created *corev1.Pod, err error) {
		err = retry.OnError(apiRetryBackoff, isTransientAPIError, func() error {
			created, err = pods.Create(ctx, pod, metav1.CreateOptions{})
			return err
		})
		return created, err
	}
	created, err := create()
	if !apierrors.IsAlreadyExists(err) {
		if err != nil {
			return nil, fmt.Errorf("create pod: %w", err)
		}
		return created, nil
	}
	if err := k.Kill(ctx, pod.Name); err != nil {
		return nil, fmt.Errorf("delete stale pod %s: %w", pod.Name, err)
	}
	ticker := time.NewTicker(podPollInterval)
	defer ticker.Stop()
	for {
		created, err = create()
		if !apierrors.IsAlreadyExists(err) {
			if err != nil {
				return nil, fmt.Errorf("recreate pod: %w", err)
			}
			return created, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("recreate pod %s: stale pod still terminating: %w", pod.Name, ctx.Err())
		case <-ticker.C:
		}
	}
}

func (k *KubernetesContainerService) waitForRunning(ctx context.Context, podName string, unschedulableGrace time.Duration) (podIP string, err error) {
	ticker := time.NewTicker(podPollInterval)
	defer ticker.Stop()
	var unschedulableSince time.Time
	for {
		pod, getErr := k.clientset.CoreV1().Pods(k.namespace).Get(ctx, podName, metav1.GetOptions{})
		if getErr == nil && pod.Status.Phase == corev1.PodRunning && pod.Status.PodIP != "" {
			return pod.Status.PodIP, nil
		}
		if getErr == nil && pod.Status.Phase == corev1.PodFailed {
			return "", fmt.Errorf("pod %s failed to schedule: %s", podName, pod.Status.Reason)
		}
		if getErr == nil && unschedulableGrace > 0 {
			if msg, ok := unschedulable(pod); !ok {
				unschedulableSince = time.Time{}
			} else if unschedulableSince.IsZero() {
				unschedulableSince = time.Now()
			} else if time.Since(unschedulableSince) >= unschedulableGrace {
				return "", fmt.Errorf("pod %s: %w: %s", podName, ErrUnschedulable, msg)
			}
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}

func unschedulable(pod *corev1.Pod) (string, bool) {
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodScheduled && c.Status == corev1.ConditionFalse && c.Reason == corev1.PodReasonUnschedulable {
			return c.Message, true
		}
	}
	return "", false
}

func (k *KubernetesContainerService) Kill(ctx context.Context, containerID string) error {
	gracePeriod := int64(0)
	err := k.clientset.CoreV1().Pods(k.namespace).Delete(ctx, containerID, metav1.DeleteOptions{
		GracePeriodSeconds: &gracePeriod,
	})
	if err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("labs.KubernetesContainerService.Kill: %w", err)
	}
	return nil
}

func (k *KubernetesContainerService) Pause(ctx context.Context, containerID string) error {
	return ErrPauseUnsupported
}

func (k *KubernetesContainerService) CPUPercent(ctx context.Context, containerID string) (float64, error) {
	return 0, ErrStatsUnsupported
}

func (k *KubernetesContainerService) Unpause(ctx context.Context, containerID string) error {
	return nil
}

func (k *KubernetesContainerService) Exec(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return k.execWithStdin(ctx, containerID, script, nil, timeoutSec)
}

func (k *KubernetesContainerService) ExecStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return k.execWithStdin(ctx, containerID, script, stdin, timeoutSec)
}

func (k *KubernetesContainerService) ExecCapture(ctx context.Context, containerID, script string, maxBytes int) (stdout, stderr string, exitCode int, err error) {
	return k.execPodN(ctx, containerID, []string{"bash", "-c", script}, nil, maxBytes)
}

func (k *KubernetesContainerService) execWithStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	escaped := strings.ReplaceAll(script, "'", "'\\''")
	cmd := fmt.Sprintf("timeout %d bash -c '%s'", timeoutSec, escaped)
	var stdinReader io.Reader
	if stdin != nil {
		stdinReader = bytes.NewReader(stdin)
	}
	return k.execPod(ctx, containerID, []string{"bash", "-c", cmd}, stdinReader)
}

func (k *KubernetesContainerService) execPod(ctx context.Context, podName string, command []string, stdin io.Reader) (stdout, stderr string, exitCode int, err error) {
	return k.execPodN(ctx, podName, command, stdin, MaxExecOutputBytes)
}

func (k *KubernetesContainerService) execPodN(ctx context.Context, podName string, command []string, stdin io.Reader, maxBytes int) (stdout, stderr string, exitCode int, err error) {
	req := k.clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(k.namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: "sandbox",
			Command:   command,
			Stdin:     stdin != nil,
			Stdout:    true,
			Stderr:    true,
		}, scheme.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(k.restConfig, "POST", req.URL())
	if err != nil {
		return "", "", -1, fmt.Errorf("labs.KubernetesContainerService.execPod: build executor: %w", err)
	}

	outBuf, errBuf := newBoundedBufferN(maxBytes), newBoundedBuffer()
	streamErr := executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  stdin,
		Stdout: outBuf,
		Stderr: errBuf,
	})
	stdout = outBuf.String()
	stderr = errBuf.String()
	if streamErr != nil {
		var codeErr utilexec.ExitError
		if errors.As(streamErr, &codeErr) {
			return stdout, stderr, codeErr.ExitStatus(), nil
		}
		return stdout, stderr, -1, fmt.Errorf("labs.KubernetesContainerService.execPod: %w", streamErr)
	}
	return stdout, stderr, 0, nil
}

func (k *KubernetesContainerService) IsRunning(ctx context.Context, containerID string) bool {
	pod, err := k.clientset.CoreV1().Pods(k.namespace).Get(ctx, containerID, metav1.GetOptions{})
	if err != nil {
		return false
	}
	return pod.Status.Phase == corev1.PodRunning
}

func (k *KubernetesContainerService) List(ctx context.Context, namePrefix string) ([]ContainerInfo, error) {
	pods, err := k.clientset.CoreV1().Pods(k.namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("labs.KubernetesContainerService.List: %w", err)
	}
	var infos []ContainerInfo
	for _, pod := range pods.Items {
		if !strings.HasPrefix(pod.Name, namePrefix) {
			continue
		}
		info := ContainerInfo{
			ID:        pod.Name,
			Name:      pod.Name,
			CreatedAt: pod.CreationTimestamp.Time,
		}
		for _, cs := range pod.Status.ContainerStatuses {
			if cs.State.Running != nil {
				info.StartedAt = cs.State.Running.StartedAt.Time
			}
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func boolPtr(b bool) *bool { return &b }

func requiresRuntimeClass(profile ImageProfile) bool {
	return profile.Elevated && profile.K8sRuntimeClass == ""
}

const (
	K8sEgressLabel    = "mindforge.io/egress"
	K8sEgressInternet = "internet"

	LabUserUID int64 = 1001
)

func int64Ptr(v int64) *int64 { return &v }

func podResources(cpu, mem resource.Quantity, pct RequestPct) corev1.ResourceRequirements {
	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    *resource.NewMilliQuantity(max(cpu.MilliValue()*int64(pct.CPU)/100, 1), resource.DecimalSI),
			corev1.ResourceMemory: *resource.NewQuantity(max(mem.Value()*int64(pct.Memory)/100, 1), resource.BinarySI),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    cpu,
			corev1.ResourceMemory: mem,
		},
	}
}
