// SPDX-FileCopyrightText: 2012 Jeramey Crawford <jeramey@antihe.ro>
// SPDX-License-Identifier: BSD-2-Clause

package crypt_test

import (
	"fmt"

	"github.com/tredoe/crypt"
	_ "github.com/tredoe/crypt/des_crypt"
	_ "github.com/tredoe/crypt/sha256_crypt"
)

func ExampleCrypt() {
	cryptInstance := crypt.SHA256.New()
	ret, _ := cryptInstance.Generate([]byte("secret"), []byte("$5$salt"))
	fmt.Println(ret)

	err := cryptInstance.Verify(ret, []byte("secret"))
	fmt.Println(err)

	// Output:
	// $5$salt$kpa26zwgX83BPSR8d7w93OIXbFt/d3UOTZaAu5vsTM6
	// <nil>
}

func ExampleCrypt_des() {
	desCrypt := crypt.DES.New()
	ret, _ := desCrypt.Generate([]byte("foob"), []byte("ar"))
	fmt.Println(ret)

	err := desCrypt.Verify(ret, []byte("foob"))
	fmt.Println(err)

	// Output:
	// arlEKn0OzVJn.
	// <nil>
}
