build:
	bunx @scalar/cli validate loyalty-openapi.json

.PHONY: preview_loyalty

preview_loyalty:
	bunx @scalar/cli reference -w -p 5700 loyalty-openapi.json

dev:
	make -j preview_loyalty
