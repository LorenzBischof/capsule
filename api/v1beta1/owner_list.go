// Copyright 2020-2026 Project Capsule Authors
// SPDX-License-Identifier: Apache-2.0

package v1beta1

type OwnerListSpec []OwnerSpec

func (in OwnerListSpec) FindOwner(name string, kind OwnerKind) OwnerSpec {
	for _, owner := range in {
		if owner.Kind == kind && owner.Name == name {
			return owner
		}
	}

	return OwnerSpec{}
}
