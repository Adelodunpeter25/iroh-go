package iroh_ffi

// On Linux the library has to match the C library of the final binary: glibc
// and musl disagree on struct sizes (pthread_attr_t on arm64, for one), and
// mixing them corrupts the stack. Build with -tags musl when linking to musl.

// #cgo linux,amd64,!musl LDFLAGS: -L${SRCDIR}/libs/x86_64-unknown-linux-gnu -liroh -lm -ldl
// #cgo linux,arm64,!musl LDFLAGS: -L${SRCDIR}/libs/aarch64-unknown-linux-gnu -liroh -lm -ldl
// #cgo linux,amd64,musl LDFLAGS: -L${SRCDIR}/libs/x86_64-unknown-linux-musl -liroh -lm
// #cgo linux,arm64,musl LDFLAGS: -L${SRCDIR}/libs/aarch64-unknown-linux-musl -liroh -lm
// #cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/libs/x86_64-apple-darwin -liroh -lm -framework Security -framework CoreFoundation -framework SystemConfiguration
// #cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/libs/aarch64-apple-darwin -liroh -lm -framework Security -framework CoreFoundation -framework SystemConfiguration
// #cgo windows,amd64 LDFLAGS: -L${SRCDIR}/libs/x86_64-pc-windows-gnu -liroh -lws2_32 -luserenv -lbcrypt -lntdll -lcrypt32 -lsecur32 -lncrypt -ladvapi32
import "C"
