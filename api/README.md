# Oolio Loyalty OpenAPI spec

The directory contains OpenAPI specification for Loyalty API, from managing members to loyalty program and rules

## OpenAPI

The OpenAPI Specification (OAS) defines a standard, language-agnostic interface to HTTP APIs which allows both humans and computers to discover and understand the capabilities of the service without access to source code, documentation, or through network traffic inspection.
When properly defined, a consumer can understand and interact with the remote service with a minimal amount of implementation logic.

An OpenAPI definition can then be used by documentation generation tools to display the API, code generation tools to generate servers and clients in various programming languages, testing tools, and many other use cases.

### OpenAPI Document

A self-contained or composite resource which defines or describes an API or elements of an API.
The OpenAPI document MUST contain at least one paths field, a components field or a webhooks field.
An OpenAPI document uses and conforms to the OpenAPI Specification.

### Learn OpenAPI

https://swagger.io/specification/
https://spec.openapis.org/oas/latest.html#

## Development

```sh
# Validate OpenAPI Specification
make

# Run development preview
make dev
```

Make sure to reload the preview page after making changes to the specification.
There is no automatic reload.
