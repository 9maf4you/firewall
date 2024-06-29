POST http://127.0.0.1:8080/api/v1/rules/
Content-Type: application/json
{
  "target": "ACCEPT",
  "src_netgroups": [
    {
      "name": "internal-networks"
    }
  ],
  "src_netresources": [
    {
      "name": "10.10.10.10/24"
    }
  ],
  "src_resources": [
    {
      "Name": "github.com"
    }
  ],
  "src_tags": [
    {
      "name": "runet"
    }
  ],
  "dst_netresources": [
    {
      "name": "10.10.0.0/8"
    }
  ],
  "dst_netgroups": [
    {
      "name": "cvs-networks"
    }
  ],
  "dst_resources": [
    {
      "Name": "github.com"
    }
  ],
  "dst_tags": [
    {
      "name": "usa"
    }
  ],
  "prot": "tcp",
  "opt": "",
  "port": [80, 443],
  "comment": "My first rule"
}
HTTP 400


POST http://127.0.0.1:8080/api/v1/netgroups/
Content-Type: application/json
{
  "name": "internal-networks"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/netgroups/
Content-Type: application/json
{
  "name": "cvs-networks"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/resources/
{ "name" : "github.com" }
HTTP 200

POST http://127.0.0.1:8080/api/v1/tags/
Content-Type: application/json
{
  "name": "usa"
}
HTTP/1.1 200

POST http://127.0.0.1:8080/api/v1/tags/
Content-Type: application/json
{
  "name": "runet"
}
HTTP/1.1 200


POST http://127.0.0.1:8080/api/v1/netresources/
{ "name" : "10.10.10.10/24" }
HTTP 200


POST http://127.0.0.1:8080/api/v1/netresources/
{ "name" : "10.10.0.0/8" }
HTTP 200


POST http://127.0.0.1:8080/api/v1/rules/
Content-Type: application/json
{
  "target": "ACCEPT",
  "src_netgroups": [
    {
      "name": "internal-networks"
    }
  ],
  "src_netresources": [
    {
      "name": "10.10.10.10/24"
    }
  ],
  "src_resources": [
    {
      "Name": "github.com"
    }
  ],
  "src_tags": [
    {
      "name": "runet"
    }
  ],
  "dst_netresources": [
    {
      "name": "10.10.0.0/8"
    }
  ],
  "dst_netgroups": [
    {
      "name": "cvs-networks"
    }
  ],
  "dst_resources": [
    {
      "Name": "github.com"
    }
  ],
  "dst_tags": [
    {
      "name": "usa"
    }
  ],
  "prot": "tcp",
  "opt": "",
  "port": [80, 443],
  "comment": "My first rule"
}
HTTP 200




GET http://127.0.0.1:8080/api/v1/rules/1
Content-Type: application/json
HTTP/1.1 200
[Asserts]
jsonpath "$.target" == "ACCEPT"
jsonpath "$.src_netgroups[0].name" == "internal-networks"
jsonpath "$.src_netresources[0].name" == "10.10.10.10/24"
jsonpath "$.src_resources[0].Name" == "github.com"
jsonpath "$.src_tags[0].name" == "runet"
jsonpath "$.dst_netresources[0].name" == "10.10.0.0/8"
jsonpath "$.dst_netgroups[0].name" == "cvs-networks"
jsonpath "$.dst_resources[0].Name" == "github.com"
jsonpath "$.dst_tags[0].name" == "usa"
jsonpath "$.prot" == "tcp"
jsonpath "$.opt" == ""
jsonpath "$.comment" == "My first rule"

DELETE http://127.0.0.1:8080/api/v1/rules/1
HTTP 200
