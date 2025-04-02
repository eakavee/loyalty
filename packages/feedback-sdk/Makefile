build: clean
	# generate client sdk from OpenAPI spec
	openapi-generator-cli generate -i ../../api/feedback-openapi.json -g typescript-fetch -o src/auto-generated
  # type check
	bunx tsc
	# esm bundle
	bun build ./src/auto-generated/index.ts --outdir dist/esm
	# commonjs bundle
	bunx tsc --module commonjs --moduleResolution node10 --noEmit false --outDir dist/cjs/

test:
	bun test src/*

clean:
	rm -rf dist
