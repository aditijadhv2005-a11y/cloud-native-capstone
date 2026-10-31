package controller

import (
	"context"
	"fmt"

	"github.com/example/app-lifecycle-operator/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	intstr "k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type ManagedAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *ManagedAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	var app v1alpha1.ManagedApp
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	replicas := int32(1)
	if app.Spec.Replicas != nil {
		replicas = *app.Spec.Replicas
	}
	port := app.Spec.Port
	if port == 0 {
		port = 8080
	}
	if app.Spec.Image == "" {
		meta.SetStatusCondition(&app.Status.Conditions, metav1.Condition{Type: "Degraded", Status: metav1.ConditionTrue, Reason: "InvalidSpec", Message: "spec.image must not be empty", ObservedGeneration: app.Generation})
		_ = r.Status().Update(ctx, &app)
		return ctrl.Result{}, nil
	}

	desired := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: app.Name, Namespace: app.Namespace}}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, desired, func() error {
		if err := controllerutil.SetControllerReference(&app, desired, r.Scheme); err != nil {
			return err
		}
		desired.Spec.Replicas = &replicas
		desired.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"app.kubernetes.io/name": app.Name}}
		desired.Spec.Template.ObjectMeta.Labels = map[string]string{"app.kubernetes.io/name": app.Name}
		desired.Spec.Template.Spec.Containers = []corev1.Container{{Name: "app", Image: app.Spec.Image, Ports: []corev1.ContainerPort{{ContainerPort: port}}, Resources: app.Spec.Resources, SecurityContext: &corev1.SecurityContext{AllowPrivilegeEscalation: ptr(false), ReadOnlyRootFilesystem: ptr(true), RunAsNonRoot: ptr(true), RunAsUser: ptr(int64(10001)), Capabilities: &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}}}}}
		return nil
	})
	if err != nil {
		logger.Error(err, "reconcile deployment")
		return ctrl.Result{}, err
	}

	svc := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: app.Name, Namespace: app.Namespace}}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		if err := controllerutil.SetControllerReference(&app, svc, r.Scheme); err != nil {
			return err
		}
		svc.Spec.Selector = map[string]string{"app.kubernetes.io/name": app.Name}
		svc.Spec.Ports = []corev1.ServicePort{{Name: "http", Port: port, TargetPort: intstrFromInt(port)}}
		svc.Spec.Type = corev1.ServiceTypeClusterIP
		return nil
	})
	if err != nil {
		logger.Error(err, "reconcile service")
		return ctrl.Result{}, err
	}

	var observed appsv1.Deployment
	if err := r.Get(ctx, types.NamespacedName{Name: app.Name, Namespace: app.Namespace}, &observed); err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	app.Status.ObservedGeneration = app.Generation
	app.Status.ReadyReplicas = observed.Status.ReadyReplicas
	ready := observed.Status.ReadyReplicas >= replicas
	status := metav1.ConditionFalse
	reason := "Progressing"
	message := fmt.Sprintf("%d/%d replicas ready", observed.Status.ReadyReplicas, replicas)
	if ready {
		status = metav1.ConditionTrue
		reason = "Available"
		message = "all desired replicas are ready"
	}
	meta.SetStatusCondition(&app.Status.Conditions, metav1.Condition{Type: "Ready", Status: status, Reason: reason, Message: message, ObservedGeneration: app.Generation})
	if err := r.Status().Update(ctx, &app); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *ManagedAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&v1alpha1.ManagedApp{}).Owns(&appsv1.Deployment{}).Owns(&corev1.Service{}).Complete(r)
}
func ptr[T any](v T) *T { return &v }

func intstrFromInt(v int32) intstr.IntOrString { return intstr.FromInt32(v) }
