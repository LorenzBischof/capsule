// Copyright 2020-2026 Project Capsule Authors
// SPDX-License-Identifier: Apache-2.0

package cache

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CompiledTargetsCache", func() {
	var c *CompiledTargetsCache[string]

	target := func(kind string) CompiledTarget {
		return CompiledTarget{
			Group:   "",
			Version: "v1",
			Kind:    kind,
		}
	}

	BeforeEach(func() {
		c = NewCompiledTargetsCache[string]()
	})

	It("returns false when key is missing", func() {
		value, ok := c.Get("missing")

		Expect(ok).To(BeFalse())
		Expect(value).To(BeNil())
	})

	It("sets and gets values", func() {
		c.Set("quota-a", []CompiledTarget{target("Pod"), target("Service")})

		value, ok := c.Get("quota-a")

		Expect(ok).To(BeTrue())
		Expect(value).To(HaveLen(2))
		Expect(value[0].Kind).To(Equal("Pod"))
		Expect(value[1].Kind).To(Equal("Service"))
		Expect(c.Stats()).To(Equal(1))
	})

	It("returns a copy from Get", func() {
		c.Set("quota-a", []CompiledTarget{target("Pod")})

		value, ok := c.Get("quota-a")
		Expect(ok).To(BeTrue())

		value[0].Kind = "Mutated"
		value = append(value, target("Service"))

		again, ok := c.Get("quota-a")
		Expect(ok).To(BeTrue())
		Expect(again).To(HaveLen(1))
		Expect(again[0].Kind).To(Equal("Pod"))
	})

	It("stores a copy from Set", func() {
		original := []CompiledTarget{target("Pod")}

		c.Set("quota-a", original)

		original[0].Kind = "Mutated"
		original = append(original, target("Service"))

		value, ok := c.Get("quota-a")
		Expect(ok).To(BeTrue())
		Expect(value).To(HaveLen(1))
		Expect(value[0].Kind).To(Equal("Pod"))
	})

	It("deletes existing values", func() {
		c.Set("quota-a", []CompiledTarget{target("Pod")})

		Expect(c.Delete("quota-a")).To(BeTrue())
		Expect(c.Delete("quota-a")).To(BeFalse())

		_, ok := c.Get("quota-a")
		Expect(ok).To(BeFalse())
		Expect(c.Stats()).To(Equal(0))
	})

	It("resets all values", func() {
		c.Set("quota-a", []CompiledTarget{target("Pod")})
		c.Set("quota-b", []CompiledTarget{target("Service")})

		Expect(c.Stats()).To(Equal(2))

		c.Reset()

		Expect(c.Stats()).To(Equal(0))

		_, ok := c.Get("quota-a")
		Expect(ok).To(BeFalse())
	})

})
