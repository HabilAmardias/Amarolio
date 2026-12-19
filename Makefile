build-amary:
	docker compose -f docker-compose.dev.yaml up amary redis_amary database_amary amary_client amary_redirect --build -d
build-auth:
	docker compose -f docker-compose.dev.yaml up auth database_auth redis_auth auth_client --build -d
build-amarolio:
	docker compose -f docker-compose.dev.yaml up gateway amarolio_client --build -d
start-amary:
	docker compose up amary redis_amary database_amary amary_client -d
start-auth:
	docker compose up auth database_auth redis_auth auth_client -d
start-amarolio:
	docker compose up gateway amarolio_client -d
stop-amary:
	docker compose down amary redis_amary database_amary amary_client
stop-auth:
	docker compose down auth database_auth redis_auth auth_client
stop-amarolio:
	docker compose down gateway amarolio_client
build-amarfin:
	docker compose -f docker-compose.dev.yaml up amarfin amarfin_client amarfin_admin --build -d
build-amarfin-client:
	docker compose -f docker-compose.dev.yaml up amarfin_client --build -d
build-amarfin-admin:
	docker compose -f docker-compose.dev.yaml up amarfin_admin --build -d
start-amarfin:
	docker compose up amarfin amarfin_client amarfin_admin -d
start-amarfin-client:
	docker compose up amarfin_client -d
start-amarfin-admin:
	docker compose up amarfin_admin -d
stop-amarfin:
	docker compose down amarfin amarfin_client amarfin_admin
stop-amarfin-client:
	docker compose down amarfin_client
stop-amarfin-admin:
	docker compose down amarfin_admin
