package rsapss

import (
	"github.com/sigstore/sigstore/pkg/signature"
)

func LoadRSAPSSSignerFromPEMFile(p string) (signature.Signer, error) {
	_ = "STUB: not implemented"
	return *new(signature.Signer), nil
}
