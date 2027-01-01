.PHONY: docker-restart docker-run env

docker-restart:
	docker compose restart

docker-run:
	docker compose up -d

# Create .env from the template (does not overwrite an existing one).
env:
	@if [ -f .env ]; then echo ".env already exists"; else cp .env.example .env && echo "Created .env — fill in values"; fi