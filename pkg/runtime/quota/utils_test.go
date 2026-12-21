// Copyright 2020-2026 Project Capsule Authors
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"
)

func TestValidateQuantity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		quantity   resource.Quantity
		wantErr    bool
		errContain string
	}{
		{
			name:     "positive integer quantity is valid",
			quantity: resource.MustParse("1"),
			wantErr:  false,
		},
		{
			name:     "positive milli quantity is valid",
			quantity: resource.MustParse("100m"),
			wantErr:  false,
		},
		{
			name:     "positive binary memory quantity is valid",
			quantity: resource.MustParse("128Mi"),
			wantErr:  false,
		},
		{
			name:     "positive decimal memory quantity is valid",
			quantity: resource.MustParse("1Gi"),
			wantErr:  false,
		},
		{
			name:       "zero quantity is invalid",
			quantity:   resource.MustParse("0"),
			wantErr:    true,
			errContain: "quantity must not be negative or 0",
		},
		{
			name:       "negative integer quantity is invalid",
			quantity:   resource.MustParse("-1"),
			wantErr:    true,
			errContain: "quantity must not be negative or 0",
		},
		{
			name:       "negative milli quantity is invalid",
			quantity:   resource.MustParse("-100m"),
			wantErr:    true,
			errContain: "quantity must not be negative or 0",
		},
		{
			name:       "negative binary quantity is invalid",
			quantity:   resource.MustParse("-128Mi"),
			wantErr:    true,
			errContain: "quantity must not be negative or 0",
		},
		{
			name:     "very small positive milli quantity is valid",
			quantity: resource.MustParse("1m"),
			wantErr:  false,
		},
		{
			name:     "large positive quantity is valid",
			quantity: resource.MustParse("999999999999"),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateQuantity(tt.quantity)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Fatalf("expected error to contain %q, got %q", tt.errContain, err.Error())
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestClampQuantityToZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   resource.Quantity
		want resource.Quantity
	}{
		{
			name: "positive quantity is unchanged",
			in:   resource.MustParse("5"),
			want: resource.MustParse("5"),
		},
		{
			name: "positive milli quantity is unchanged",
			in:   resource.MustParse("250m"),
			want: resource.MustParse("250m"),
		},
		{
			name: "zero quantity is unchanged",
			in:   resource.MustParse("0"),
			want: resource.MustParse("0"),
		},
		{
			name: "negative integer quantity is clamped to zero",
			in:   resource.MustParse("-5"),
			want: resource.MustParse("0"),
		},
		{
			name: "negative milli quantity is clamped to zero",
			in:   resource.MustParse("-250m"),
			want: resource.MustParse("0"),
		},
		{
			name: "negative memory quantity is clamped to zero",
			in:   resource.MustParse("-1Gi"),
			want: resource.MustParse("0"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.in.DeepCopy()

			ClampQuantityToZero(&got)

			if got.Cmp(tt.want) != 0 {
				t.Fatalf("expected %q, got %q", tt.want.String(), got.String())
			}
		})
	}
}

func TestClampQuantityToZeroMutatesOnlyNegativeInput(t *testing.T) {
	t.Parallel()

	q := resource.MustParse("-10")
	ClampQuantityToZero(&q)

	if q.Cmp(resource.MustParse("0")) != 0 {
		t.Fatalf("expected quantity to be clamped to zero, got %q", q.String())
	}

	q = resource.MustParse("10")
	ClampQuantityToZero(&q)

	if q.Cmp(resource.MustParse("10")) != 0 {
		t.Fatalf("expected positive quantity to remain unchanged, got %q", q.String())
	}
}
