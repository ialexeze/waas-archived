package cmdutil

import "github.com/spf13/pflag"

// Signing are the signing flags plan and deliver share, which waas.yaml's
// deliver.signing fills.
type Signing struct {
	Key              string
	Keyless          bool
	Identity, Issuer string
	SBOM             bool
}

// SigningFlags declares them on fs.
func SigningFlags(fs *pflag.FlagSet, s *Signing) {
	fs.StringVar(&s.Key, "signing-key", "", "sign with this cosign key reference")
	fs.BoolVar(&s.Keyless, "signing-keyless", false, "sign keyless, with the CI's OIDC identity")
	fs.StringVar(&s.Identity, "signing-identity", "", "keyless: a regular expression of the identities trusted to have signed a promoted image (default: the repository's GitHub workflows)")
	fs.StringVar(&s.Issuer, "signing-issuer", "", "keyless: their OIDC issuer (default: GitHub Actions')")
	fs.BoolVar(&s.SBOM, "sbom", true, "attest each signed image's SBOM, CycloneDX from Trivy, signed the same way")
}
