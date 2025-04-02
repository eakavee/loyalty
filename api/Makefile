build:
	bunx @scalar/cli validate loyalty-openapi.json

.PHONY: preview_loyalty

preview_loyalty:
	bunx @scalar/cli reference -w -p 5700 loyalty-openapi.json

.PHONY: preview_feedback

preview_feedback:
	bunx @scalar/cli reference -w -p 5701 feedback-openapi.json

dev:
	make -j preview_loyalty
