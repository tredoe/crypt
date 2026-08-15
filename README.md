# crypt - A password hashing library for Go

crypt provides pure golang implementations of UNIX's crypt(3).

The goal of crypt is to bring a library of many common and popular password
hashing algorithms to Go and to provide a simple and consistent interface to
each of them. As every hashing method is implemented in pure Go, this library
should be as portable as Go itself.

Supported Algorithms:
- Traditional DES (13-character standard UNIX crypt(3))
- MD5-crypt ($1$)
- Apache APR1 ($apr1$)
- SHA-256-crypt ($5$)
- SHA-512-crypt ($6$)

All hashing methods come with a test suite which verifies their operation
against itself as well as the output of other password hashing implementations
to ensure compatibility with them.

I hope you find this library to be useful and easy to use!

**NOTE:** the package is a fork from 'github.com/GehirnInc/crypt'.

## Install

	go get github.com/tredoe/crypt@latest


## Usage

```go
package main

import (
	"fmt"

	"github.com/tredoe/crypt"
	_ "github.com/tredoe/crypt/sha256_crypt"
	_ "github.com/tredoe/crypt/des_crypt"
)

func main() {
	// SHA-256
	c := crypt.SHA256.New()
	hash, _ := c.Generate([]byte("secret"), []byte("$5$salt"))
	fmt.Println(hash)

	// Traditional DES (legacy verification)
	des := crypt.DES.New()
	desHash, _ := des.Generate([]byte("foob"), []byte("ar"))
	fmt.Println(desHash) // arlEKn0OzVJn.
}
```

## Security Note

Traditional DES-based crypt(3) is cryptographically obsolete and provided exclusively
for backwards compatibility, legacy password verification, and data migration.

## Documentation

The documentation is available on
[go.dev](https://pkg.go.dev/github.com/tredoe/crypt)

## License

The source files are distributed under the *BSD 2-Clause "Simplified" License*
