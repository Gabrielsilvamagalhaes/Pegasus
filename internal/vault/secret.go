// Package vault keeps secrets in the OS keyring. It is the only package that
// touches the keyring library; everything else holds a host.SecretRef.
package vault

import "log/slog"

const redactedSecret = "[redacted]"

// Secret is a password, passphrase or key material on its way to or from the
// keyring. It prints, logs and encodes as "[redacted]", also inside another
// struct; only an explicit conversion reads it. Decoding JSON into one keeps
// the real value: that is how the frontend sends it.
//
//	credential := ssh.Password(secret)
type Secret string

// String hides the secret from fmt verbs.
//
//	fmt.Sprint(vault.Secret("s3cret")) // "[redacted]"
func (s Secret) String() string { return redactedSecret }

// GoString hides the secret from the %#v verb.
//
//	fmt.Sprintf("%#v", vault.Secret("s3cret")) // "[redacted]"
func (s Secret) GoString() string { return redactedSecret }

// LogValue hides the secret from slog.
//
//	slog.Info("event", "secret", secret) // secret=[redacted]
func (s Secret) LogValue() slog.Value { return slog.StringValue(redactedSecret) }

// MarshalText hides the secret from encoding/json, and so from events.
//
//	json.Marshal(vault.Secret("s3cret")) // "[redacted]"
func (s Secret) MarshalText() ([]byte, error) { return []byte(redactedSecret), nil }
