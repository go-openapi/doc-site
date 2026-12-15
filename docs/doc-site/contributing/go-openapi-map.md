---
title: The go-openapi ecosystem
description: Getting oriented in the go-openapi ecosystem
weight: 55
---

## Getting started

The diagram below displays a family picture of the `go-openapi` eco-system, on top of which `go-swagger` is built.

Not represented: all packages use `github.com/go-openapi/testify/v2` as a test dependency. This our opinionated fork of the great
`github.com/stretchr/testify`.

Not represented: mono-repos exposes finer-grained dependencies (e.g. `swag`,`codegen`...).

{{< mermaid >}}
---
title: "Direct package dependencies (excl. test dependencies, mono-repo modules collapsed)"
---
flowchart TD
    GOSWAGGER["go-swagger"]
    RUNTIME["go-openapi/runtime"]
    LOADS["go-openapi/loads"]
    ANALYSIS["go-openapi/analysis"]
    VALIDATE["go-openapi/validate"]
    SPEC["go-openapi/spec"]
    JSONR["go-openapi/jsonreference"]
    JSONP["go-openapi/jsonpointer"]
    STRFMT["go-openapi/strfmt"]
    ERRORS["go-openapi/errors"]
    SWAG["go-openapi/swag"]
    INFLECT["go-openapi/inflect"]
    CODESCAN["go-openapi/codescan"]
    CODEGEN["go-openapi/codegen"]
    YAML["go-openapi/go-yaml"]
    COREJSON["go-openapi/core/json"]

    GOSWAGGER-->ANALYSIS
    GOSWAGGER-->CODEGEN
    GOSWAGGER-->CODESCAN
    GOSWAGGER-->ERRORS
    GOSWAGGER-->YAML
    GOSWAGGER-->LOADS
    GOSWAGGER-->RUNTIME
    GOSWAGGER-->SPEC
    GOSWAGGER-->STRFMT
    GOSWAGGER-->SWAG
    GOSWAGGER-->VALIDATE
    
    RUNTIME-->ANALYSIS
    RUNTIME-->ERRORS
    RUNTIME-->LOADS
    RUNTIME-->SPEC
    RUNTIME-->STRFMT
    RUNTIME-->SWAG
    RUNTIME-->VALIDATE

    LOADS-->ANALYSIS
    LOADS-->SPEC
    LOADS-->SWAG
    
    ANALYSIS-->JSONP
    ANALYSIS-->SPEC
    ANALYSIS-->STRFMT
    ANALYSIS-->SWAG

    VALIDATE-->ANALYSIS
    VALIDATE-->ERRORS
    VALIDATE-->JSONP
    VALIDATE-->LOADS
    VALIDATE-->SPEC
    VALIDATE-->STRFMT
    VALIDATE-->SWAG

    SPEC-->JSONP
    SPEC-->JSONR
    SPEC-->SWAG

    JSONR-->JSONP

    STRFMT-->ERRORS

    CODESCAN-- mangling -->CODEGEN
    CODESCAN-->YAML
    CODESCAN-->SPEC

    CODEGEN-->INFLECT
    CODEGEN-->SWAG

    COREJSON-- pools -->SWAG

    SWAG-- yamlutils -->YAML

    YAML-- pools -->SWAG
    YAML-- pools -->COREJSON
{{< /mermaid >}}

### Supported go versions

We want to always support the **two most recent minor versions of the go compiler**.

However, we try to avoid introducing breaking changes, especially on the more
stable `go-openapi` repos.

When a deprecation or a change comes from the go language or the standard library, we handle this with build tags.

Notice the very important blank line after your build tag comment line.

Example (from `go-openapi/swag`):
```go
//go:build !go1.8

package swag

import "net/url"

func pathUnescape(path string) (string, error) {
	return url.QueryUnescape(path)
}
```

## Test dependencies and integration tests

Test dependencies may exhibit apparent cycles: independent submodules are used to run integration tests.

{{< mermaid >}}
---
title: "Test dependencies"
---
flowchart TD
    ALL["*"]
    TESTIFY["go-openapi/testify/v2"]
    CONFORMANCE["go-openapi/conformance-suites"]
    LOADS["go-openapi/loads"]
    RUNTIME["go-openapi/runtime"]
    VALIDATE["go-openapi/validate"]

    ALL --> TESTIFY
    TESTIFY-. (opt-in) .-> YAML
    RUNTIME-. (indirect) .-> YAML
    LOADS-. (indirect) .-> YAML
    VALIDATE --> YAML
    YAML-. (integration) .-> CONFORMANCE
{{< /mermaid >}}
