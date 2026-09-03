/*
Copyright 2022-2026 Nutanix, Inc.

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
	"context"
	"net/netip"
	"regexp"

	"github.com/nutanix-cloud-native/ndb-operator/common/util"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

const (
	defaultContainerDatabaseUsernameKey = "username"
	defaultContainerDatabasePasswordKey = "password"
)

var (
	minContainerDatabaseStorage  = resource.MustParse("25Gi")
	maxContainerDatabaseStorage  = resource.MustParse("500Gi")
	containerDatabaseNamePattern = regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)
)

// +kubebuilder:object:generate=false
type ContainerDatabaseCustomDefaulter struct{}

var _ admission.CustomDefaulter = &ContainerDatabaseCustomDefaulter{}
var _ admission.CustomValidator = &ContainerDatabase{}

func (r *ContainerDatabase) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		WithDefaulter(&ContainerDatabaseCustomDefaulter{}).
		WithValidator(r).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-ndb-nutanix-com-v1alpha1-containerdatabase,mutating=true,failurePolicy=fail,sideEffects=None,groups=ndb.nutanix.com,resources=containerdatabases,verbs=create;update,versions=v1alpha1,name=mcontainerdatabase.kb.io,admissionReviewVersions=v1

func (d *ContainerDatabaseCustomDefaulter) Default(_ context.Context, obj runtime.Object) error {
	database := obj.(*ContainerDatabase)
	if database.Spec.CredentialsSecretRef.UsernameKey == "" {
		database.Spec.CredentialsSecretRef.UsernameKey = defaultContainerDatabaseUsernameKey
	}
	if database.Spec.CredentialsSecretRef.PasswordKey == "" {
		database.Spec.CredentialsSecretRef.PasswordKey = defaultContainerDatabasePasswordKey
	}
	if database.Spec.Replicas == 0 {
		database.Spec.Replicas = 1
	}
	return nil
}

// +kubebuilder:webhook:path=/validate-ndb-nutanix-com-v1alpha1-containerdatabase,mutating=false,failurePolicy=fail,sideEffects=None,groups=ndb.nutanix.com,resources=containerdatabases,verbs=create;update,versions=v1alpha1,name=vcontainerdatabase.kb.io,admissionReviewVersions=v1

func (r *ContainerDatabase) ValidateCreate(_ context.Context, obj runtime.Object) (admission.Warnings, error) {
	database := obj.(*ContainerDatabase)
	return nil, validateContainerDatabase(database)
}

func (r *ContainerDatabase) ValidateUpdate(_ context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	oldDatabase := oldObj.(*ContainerDatabase)
	newDatabase := newObj.(*ContainerDatabase)
	errs := validateContainerDatabaseFields(newDatabase)
	specPath := field.NewPath("spec")
	oldImmutableSpec := oldDatabase.Spec
	oldImmutableSpec.Replicas = newDatabase.Spec.Replicas
	if !equality.Semantic.DeepEqual(oldImmutableSpec, newDatabase.Spec) {
		errs = append(errs, field.Forbidden(specPath, "only replicas may be changed after creation"))
	}
	if newDatabase.Spec.Replicas < oldDatabase.Spec.Replicas {
		errs = append(errs, field.Forbidden(specPath.Child("replicas"),
			"scale-down is not supported; replicas may only be increased"))
	}
	return nil, containerDatabaseInvalidError(newDatabase.Name, errs)
}

func (r *ContainerDatabase) ValidateDelete(_ context.Context, _ runtime.Object) (admission.Warnings, error) {
	return nil, nil
}

func validateContainerDatabase(database *ContainerDatabase) error {
	return containerDatabaseInvalidError(database.Name, validateContainerDatabaseFields(database))
}

func validateContainerDatabaseFields(database *ContainerDatabase) field.ErrorList {
	errs := validateContainerDatabaseSpec(&database.Spec, field.NewPath("spec"))
	namePath := field.NewPath("metadata").Child("name")
	if len(database.Name) > 50 {
		errs = append(errs, field.TooLong(namePath, database.Name, 50))
	}
	if !containerDatabaseNamePattern.MatchString(database.Name) {
		errs = append(errs, field.Invalid(namePath, database.Name,
			"must start with a lowercase letter and contain only lowercase letters, digits, or hyphens"))
	}
	return errs
}

func containerDatabaseInvalidError(name string, errs field.ErrorList) error {
	if len(errs) == 0 {
		return nil
	}
	return apierrors.NewInvalid(GroupVersion.WithKind("ContainerDatabase").GroupKind(), name, errs)
}

func validateContainerDatabaseSpec(spec *ContainerDatabaseSpec, path *field.Path) field.ErrorList {
	var errs field.ErrorList

	appendValidationErrors(&errs, path.Child("ndbRef"), spec.NDBRef, validation.IsDNS1123Subdomain(spec.NDBRef))
	appendValidationErrors(&errs, path.Child("namespace"), spec.Namespace, validation.IsDNS1123Label(spec.Namespace))

	credentialsPath := path.Child("credentialsSecretRef")
	appendValidationErrors(&errs, credentialsPath.Child("name"), spec.CredentialsSecretRef.Name,
		validation.IsDNS1123Subdomain(spec.CredentialsSecretRef.Name))
	appendValidationErrors(&errs, credentialsPath.Child("usernameKey"), spec.CredentialsSecretRef.UsernameKey,
		validation.IsConfigMapKey(spec.CredentialsSecretRef.UsernameKey))
	appendValidationErrors(&errs, credentialsPath.Child("passwordKey"), spec.CredentialsSecretRef.PasswordKey,
		validation.IsConfigMapKey(spec.CredentialsSecretRef.PasswordKey))
	if spec.CredentialsSecretRef.UsernameKey == spec.CredentialsSecretRef.PasswordKey {
		errs = append(errs, field.Invalid(credentialsPath, spec.CredentialsSecretRef,
			"usernameKey and passwordKey must be different"))
	}

	validateExtID(&errs, path.Child("kubernetesClusterRef").Child("extId"), spec.KubernetesClusterRef.ExtID)
	profilesPath := path.Child("profiles")
	validateExtID(&errs, profilesPath.Child("software").Child("extId"), spec.Profiles.Software.ExtID)
	validateExtID(&errs, profilesPath.Child("compute").Child("extId"), spec.Profiles.Compute.ExtID)
	validateExtID(&errs, profilesPath.Child("databaseParameters").Child("extId"), spec.Profiles.DatabaseParameters.ExtID)
	if spec.Profiles.Network != nil {
		validateExtID(&errs, profilesPath.Child("network").Child("extId"), spec.Profiles.Network.ExtID)
	}

	size, exact := spec.Storage.Size.AsInt64()
	minSize, _ := minContainerDatabaseStorage.AsInt64()
	maxSize, _ := maxContainerDatabaseStorage.AsInt64()
	sizePath := path.Child("storage").Child("size")
	if !exact {
		errs = append(errs, field.Invalid(sizePath, spec.Storage.Size.String(),
			"must resolve to a whole-byte value representable as int64"))
	} else if size < minSize || size > maxSize {
		errs = append(errs, field.Invalid(sizePath, spec.Storage.Size.String(),
			"must be between 25Gi and 500Gi inclusive"))
	}

	if spec.RequestedIP != "" {
		address, err := netip.ParseAddr(spec.RequestedIP)
		if err != nil || !address.Is4() || address.IsUnspecified() || address.IsMulticast() {
			errs = append(errs, field.Invalid(path.Child("requestedIP"), spec.RequestedIP,
				"must be a valid unicast IPv4 address"))
		}
		if spec.Profiles.Network == nil {
			errs = append(errs, field.Required(profilesPath.Child("network"),
				"a network profile is required when requestedIP is set"))
		}
	}

	if spec.Replicas < 1 || spec.Replicas > 3 {
		errs = append(errs, field.Invalid(path.Child("replicas"), spec.Replicas,
			"must be between 1 and 3 inclusive"))
	}

	seenProperties := make(map[string]struct{}, len(spec.DatabaseProperties))
	for i, property := range spec.DatabaseProperties {
		propertyPath := path.Child("databaseProperties").Index(i)
		appendValidationErrors(&errs, propertyPath.Child("key"), property.Key, validation.IsConfigMapKey(property.Key))
		if _, exists := seenProperties[property.Key]; exists {
			errs = append(errs, field.Duplicate(propertyPath.Child("key"), property.Key))
		}
		seenProperties[property.Key] = struct{}{}
	}

	return errs
}

func validateExtID(errs *field.ErrorList, path *field.Path, extID string) {
	if err := util.ValidateUUID(extID); err != nil {
		*errs = append(*errs, field.Invalid(path, extID, "must be a valid UUID"))
	}
}

func appendValidationErrors(errs *field.ErrorList, path *field.Path, value string, messages []string) {
	for _, message := range messages {
		*errs = append(*errs, field.Invalid(path, value, message))
	}
}
