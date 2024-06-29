POST http://127.0.0.1:8080/api/v1/netgroups/
Content-Type: application/json
{
  "name": "newnetgroup"
}
HTTP/1.1 200

POST http://127.0.0.1:8080/api/v1/netgroups/
Content-Type: application/json
{
  "name": "newnetgroup"
}
HTTP/1.1 422

GET http://127.0.0.1:8080/api/v1/netgroups/
Query: name=newnetgroup
HTTP/1.1 200


GET http://127.0.0.1:8080/api/v1/netgroups/
HTTP/1.1 200
[Asserts]
jsonpath "$.[0].name" == "newnetgroup"


DELETE http://127.0.0.1:8080/api/v1/netgroups/1
HTTP/1.1 200


GET http://127.0.0.1:8080/api/v1/netgroups/
Query: name=newgroup
HTTP/1.1 200
[Asserts]
jsonpath "$" count == 0