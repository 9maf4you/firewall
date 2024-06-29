POST http://127.0.0.1:8080/api/v1/tags/
Content-Type: application/json
{
  "name": "newtag"
}
HTTP/1.1 200

POST http://127.0.0.1:8080/api/v1/tags/
Content-Type: application/json
{
  "name": "newtag"
}
HTTP/1.1 422

GET http://127.0.0.1:8080/api/v1/tags/
Query: name=newtag
HTTP/1.1 200


GET http://127.0.0.1:8080/api/v1/tags/
HTTP/1.1 200
[Asserts]
jsonpath "$.[0].name" == "newtag"


DELETE http://127.0.0.1:8080/api/v1/tags/1
HTTP/1.1 200


GET http://127.0.0.1:8080/api/v1/tags/
Query: name=newtag
HTTP/1.1 200
[Asserts]
jsonpath "$" count == 0