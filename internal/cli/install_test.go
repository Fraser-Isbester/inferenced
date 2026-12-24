package cli

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// writeExecutable creates an executable file at path, with its parent dirs.
func writeExecutable(path string) {
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755)).To(Succeed()) //nolint:gosec // test binary must be executable
}

var _ = Describe("servicePath", func() {
	// A Homebrew cask layout: the real binary lives under a versioned
	// Caskroom directory, and bin/inferenced is a symlink to it.
	var root, real, link string

	BeforeEach(func() {
		// Resolve the temp dir itself (macOS puts it behind /var -> /private/var)
		// so only the layout's own link is followed.
		var err error
		root, err = filepath.EvalSymlinks(GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		real = filepath.Join(root, "Caskroom", "inferenced", "0.1.0", "inferenced")
		link = filepath.Join(root, "bin", "inferenced")
		writeExecutable(real)
		Expect(os.MkdirAll(filepath.Dir(link), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join("..", "Caskroom", "inferenced", "0.1.0", "inferenced"), link)).To(Succeed())
	})

	It("uses the PATH link when the running executable is already resolved (Linux)", func() {
		GinkgoT().Setenv("PATH", filepath.Join(root, "bin"))
		got, err := servicePath(real)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(link))
	})

	It("uses the PATH link when the running executable is the link (macOS)", func() {
		GinkgoT().Setenv("PATH", filepath.Join(root, "bin"))
		got, err := servicePath(link)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(link))
	})

	It("uses the PATH link when its target has a versioned name", func() {
		versioned := filepath.Join(root, "Cellar", "inferenced-0.1.0")
		writeExecutable(versioned)
		Expect(os.Remove(link)).To(Succeed())
		Expect(os.Symlink(versioned, link)).To(Succeed())
		GinkgoT().Setenv("PATH", filepath.Join(root, "bin"))
		got, err := servicePath(versioned)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(link))
	})

	It("keeps the resolved executable when PATH finds a different binary", func() {
		other := filepath.Join(root, "other", "inferenced")
		writeExecutable(other)
		GinkgoT().Setenv("PATH", filepath.Join(root, "other"))
		got, err := servicePath(link)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(real))
	})

	It("keeps the resolved executable when the command is not on PATH", func() {
		GinkgoT().Setenv("PATH", filepath.Join(root, "empty"))
		got, err := servicePath(link)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(real))
	})
})
