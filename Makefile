.PHONY: env

# Create .env from the template (does not overwrite an existing one).
env:
	@if [ -f .env ]; then echo ".env already exists"; else cp .env.example .env && echo "Created .env — fill in values"; fi
