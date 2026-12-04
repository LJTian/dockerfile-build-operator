package v1alpha1

type SecretRef struct {
	Name string `json:"name,omitempty"` // 密钥名称
}

type GitSource struct {

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url"` // 代码仓库 URL
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Ref string `json:"ref"` // 引用

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=branch;tag;commit
	RefKind string `json:"refKind"` // 引用类型
	// +optional
	SecretRef *SecretRef `json:"secretRef,omitempty"`
}

type BuildOutput struct {
	// +kubebuilder:validation:Required
	Image string `json:"image"` // 镜像
	// +optional
	PushSecretRef *SecretRef `json:"pushSecretRef,omitempty"`
	// +optional
	Insecure bool `json:"insecure,omitempty"` // 不安全
}

type BuilderConfig struct {
	// +kubebuilder:validation:Enum=buildah;kaniko
	// +kubebuilder:default="buildah"
	Driver string `json:"driver,omitempty"` // 驱动
	// +optional
	Image string `json:"image,omitempty"` // 镜像
	// +optional
	ImagePullSecretRef *SecretRef `json:"imagePullSecretRef,omitempty"`
}

type JobReference struct { 
	Name string `json:"name"` // 作业名称
}




