/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// DockerfileBuildSpec defines the desired state of DockerfileBuild
type DockerfileBuildSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// foo is an example field of DockerfileBuild. Edit dockerfilebuild_types.go to remove/update
	// +optional
	// Foo *string `json:"foo,omitempty"`
	
	// +kubebuilder:validation:Required
	Git GitSource `json:"git"`  // 代码仓库
	
	// +kubebuilder:validation:Required
	DockerfilePath string `json:"dockerfile"` // Dockerfile 文件路径
	// +kubebuilder:default="."
	// +optional
	Context string `json:"context,omitempty"` // 上下文路径

	// +optional
	BuildArgs map[string]string `json:"buildArgs,omitempty"` // 构建参数

	// +kubebuilder:validation:Required
	Output BuildOutput `json:"output"` // 输出

	// +optional
	Builder BuilderConfig `json:"builder,omitempty"` // 构建器配置

	// +kubebuilder:default=900
	// +optional
	TimeoutSeconds int32 `json:"timeoutSeconds,omitempty"` // 超时时间
	// +kubebuilder:default=3600
	// +optional
	TTLSecondsAfterFinished int32 `json:"ttlSecondsAfterFinished,omitempty"` // 完成后的 TTL 时间
	// +optional
	ServiceAccountName 	string `json:"serviceAccountName,omitempty"` // 服务账号
}

// DockerfileBuildStatus defines the observed state of DockerfileBuild.
type DockerfileBuildStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the DockerfileBuild resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state

	ObservedGeneration int64 `json:"observedGeneration,omitempty"` // 观察到的生成

	// +kubebuilder:validation:Enum=Pending;Running;Succeeded;Failed;Unknown
	Phase 	string `json:"phase,omitempty"`
	Reason 	string `json:"reason,omitempty"` // 原因
	Message string `json:"message,omitempty"` // 消息

	JobRef *JobReference `json:"jobRef,omitempty"`

	Image 	string `json:"image,omitempty"` // 镜像
	Digest string `json:"digest,omitempty"` // 摘要	镜像摘要

	StartTime *metav1.Time `json:"startTime,omitempty"` // 开始时间
	CompletionTime *metav1.Time `json:"completionTime,omitempty"` // 完成时间

	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"` // 条件
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// DockerfileBuild is the Schema for the dockerfilebuilds API
type DockerfileBuild struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DockerfileBuild
	// +required
	Spec DockerfileBuildSpec `json:"spec"`

	// status defines the observed state of DockerfileBuild
	// +optional
	Status DockerfileBuildStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// DockerfileBuildList contains a list of DockerfileBuild
type DockerfileBuildList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []DockerfileBuild `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &DockerfileBuild{}, &DockerfileBuildList{})
		return nil
	})
}
