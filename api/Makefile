build:
	npx @scalar/cli validate loyalty-openapi.json

.PHONY: preview_loyalty

preview_loyalty:
	npx @scalar/cli reference -w -p 5700 loyalty-openapi.json

dev:
	make -j preview_loyalty
