# only for postgres database
miniHotelCont:
	docker run --name miniHotelCont  -p 5433:5432 -e POSTGRES_USER=asad -e POSTGRES_PASSWORD=az11 -d postgres:12-alpine

accesscontainer:
	docker exec -it miniHotelCont psql -U asad

createdb:
	docker exec -it miniHotelCont createdb --username=asad --owner=asad mini-hotel-db

accessdb:
	docker exec -it miniHotelCont psql -U asad -d mini-hotel-db

dropdb:
	docker exec -it miniHotelCont dropdb -U asad mini-hotel-db


#you’re telling make that createdb is a command (a “phony” target), not the name of a file.
.PHONY: miniHotelCont accesscontainer createdb accessdb dropdb 