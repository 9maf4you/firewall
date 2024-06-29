POST http://127.0.0.1:8080/api/v1/groups/
Content-Type: application/json
{
  "name": "newgroup"
}
HTTP/1.1 200

POST http://127.0.0.1:8080/api/v1/groups/
Content-Type: application/json
{
  "name": "newgroup"
}
HTTP/1.1 422

GET http://127.0.0.1:8080/api/v1/groups/
Query: name=newgroup
HTTP/1.1 200

POST http://127.0.0.1:8080/api/v1/resources/
{ "name" : "resource1" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/resources/
{ "name" : "resource2" }
HTTP 200

PATCH http://127.0.0.1:8080/api/v1/groups/
Content-Type: application/json
{
  "group": "newgroup",
  "resources": [
        "resource1",
        "resource2"
    ]
}

GET http://127.0.0.1:8080/api/v1/groups/
HTTP/1.1 200
[Asserts]
jsonpath "$.[0].name" == "newgroup"


DELETE http://127.0.0.1:8080/api/v1/groups/1
HTTP/1.1 200


GET http://127.0.0.1:8080/api/v1/groups/
Query: name=newgroup
HTTP/1.1 200
[Asserts]
jsonpath "$" count == 0
