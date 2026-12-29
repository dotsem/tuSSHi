package config

import "strings"

const (
	keyHostName      = "HostName"
	keyUser          = "User"
	keyPort          = "Port"
	keyIdentityFile  = "IdentityFile"
	keyForwardAgent  = "ForwardAgent"
	keyProxyJump     = "ProxyJump"
	keyIdentityAgent = "IdentityAgent"
)

// managedKeys lists the options the host form edits, in the order new ones are written.
var managedKeys = []string{keyHostName, keyUser, keyPort, keyIdentityFile, keyProxyJump, keyForwardAgent}

// canonicalKey returns the standard spelling of a managed key, and any other key unchanged.
func canonicalKey(key string) string {
	for _, managed := range managedKeys {
		if strings.EqualFold(managed, key) {
			return managed
		}
	}
	return key
}
