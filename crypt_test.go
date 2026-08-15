// SPDX-FileCopyrightText: 2013 Jonás Melián
// SPDX-License-Identifier: BSD-2-Clause

package crypt_test

import (
	"strings"
	"testing"

	"github.com/tredoe/crypt"
	_ "github.com/tredoe/crypt/apr1_crypt"
	_ "github.com/tredoe/crypt/des_crypt"
)

func TestSupport(t *testing.T) {
	hash := "$apr1$salt$hash"
	_, err := crypt.NewFromHash(hash)
	if err != nil {
		t.Errorf("expect support for hash: %q", hash)
	}

	hash = "$unknown$salt$hash"
	if _, err = crypt.NewFromHash(hash); err == nil {
		t.Fatalf("expect no support for hash: %q", hash)
	}
	if !strings.HasSuffix(err.Error(), "$unknown$") {
		t.Error("expect that error got the crypt magic identifier")
	}

	// Traditional DES hash
	c, err := crypt.NewFromHash("arlEKn0OzVJn.")
	if err != nil {
		t.Errorf("expect support for DES hash: %v", err)
	}
	if err := c.Verify("arlEKn0OzVJn.", []byte("foob")); err != nil {
		t.Errorf("verify failed for DES hash: %v", err)
	}

	// Invalid DES hash (wrong trailing bits)
	if _, err := crypt.NewFromHash("arlEKn0OzVJn/"); err == nil {
		t.Errorf("expected error for invalid DES hash")
	}
}

func TestNewDES(t *testing.T) {
	if !crypt.DES.Available() {
		t.Fatalf("crypt.DES should be available")
	}
	c := crypt.DES.New()
	hash, err := c.Generate([]byte("foob"), []byte("ar"))
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if hash != "arlEKn0OzVJn." {
		t.Errorf("expected arlEKn0OzVJn., got %q", hash)
	}
}
