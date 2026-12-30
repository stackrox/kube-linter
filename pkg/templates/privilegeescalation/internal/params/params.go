package params

// Params represents the params accepted by this template.
type Params struct {
	// RequireExplicitFalse, when true, also flags containers that do not
	// explicitly set allowPrivilegeEscalation to false. This is useful for
	// compliance regimes (for example, the Kubernetes Pod Security
	// Standards "restricted" profile) that require the field to be set
	// explicitly rather than relying on the default.
	RequireExplicitFalse bool `json:"requireExplicitFalse"`
}
