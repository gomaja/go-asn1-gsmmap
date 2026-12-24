module github.com/gomaja/go-asn1-gsmmap

go 1.26.9

require (
	github.com/gomaja/go-3gpp-identity v0.0.0-20261224074428-a959dcb07fa0
	github.com/gomaja/go-asn1 v0.0.0-20261224193523-472a72c346df
	github.com/gomaja/go-gad v0.0.0-20261223025257-722f4ffd3ff0
	github.com/gomaja/go-sms v0.0.0-20261223000457-46043c0a60e9
	github.com/gomaja/go-tbcd v0.0.0-20261223024501-827883371843
	github.com/google/go-cmp v0.7.0
)

retract (
	v1.0.3 // Published only to retract v1.0.0 to v1.0.2; depend on the main branch.
	v1.0.2 // Predates the main-only API; depend on the main branch.
	v1.0.1 // Predates the main-only API; depend on the main branch.
	v1.0.0 // Predates the main-only API; depend on the main branch.
)
