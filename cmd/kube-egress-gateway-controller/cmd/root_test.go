// Copyright (c) Microsoft Corporation.
// Licensed under the MIT license.

package cmd

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestBYOPrefixAuthorizationDefaultsToWarningOnly(t *testing.T) {
	flag := rootCmd.Flags().Lookup("enforce-byo-prefix-authorization")
	if flag == nil {
		t.Fatal("BYO prefix authorization flag is missing")
	}
	if flag.DefValue != "false" || enforceBYOPrefixAuthorization {
		t.Fatal("BYO prefix authorization must default to warning-only mode")
	}
}

func TestValidateSecretNamespace(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		wantErr   bool
	}{
		{name: "configured", namespace: "controller"},
		{name: "empty", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSecretNamespace(tt.namespace)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateSecretNamespace(%q) error = %v, wantErr %v", tt.namespace, err, tt.wantErr)
			}
		})
	}
}

func TestSecretCacheOptionsScopesSecretsToConfiguredNamespace(t *testing.T) {
	options := secretCacheOptions("controller")
	for object, byObject := range options.ByObject {
		if _, ok := object.(*corev1.Secret); ok {
			if got, want := byObject.Field.String(), "metadata.namespace=controller"; got != want {
				t.Fatalf("secret cache field selector = %q, want %q", got, want)
			}
			return
		}
	}
	t.Fatal("secret cache options do not configure a Secret cache")
}
