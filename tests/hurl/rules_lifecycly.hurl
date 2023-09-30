
POST http://127.0.0.1:8080/api/v1/rule/
{
  "target": "ACCEPT",
  "prot": "tcp",
  "opt": 0,
  "source": [{
    "type": 2,
    "ds": 2,
    "name": "hurlsrc1"
  },{
    "type": 2,
    "ds": 2,
    "name": "hurlsrc2"
  }
],
  "destination": [{
    "type": 1,
    "ds": 1,
    "name": "hurltestdst"
  }
],
  "goto": false,
  "matchers": null
}
HTTP 200

GET http://127.0.0.1:8080/api/v1/table/hurltestdst
HTTP 200
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.target" == "DROP"
jsonpath "$.prot" == "tcp"
jsonpath "$.opt" == 0
jsonpath "$.source[0].ID" == 1
jsonpath "$.source[0].ds" == 1
jsonpath "$.source[0].type" == 1
jsonpath "$.source[0].name" == "src1"
jsonpath "$.source[0].ID" == 1
jsonpath "$.destination[0].ds" == 1
jsonpath "$.destination[0].type" == 1
jsonpath "$.destination[0].name" == "hurltestdst"
#jsonpath "$.goto" == false
#jsonpath "$.matchers" == null


{
          "ID": 7,
          "CreatedAt": "0001-01-01T00:00:00Z",
          "UpdatedAt": "0001-01-01T00:00:00Z",
          "DeletedAt": null,
          "TrafikKind": 0,
          "target": "ACCEPT",
          "prot": "tcp",
          "opt": 0,
          "source": [
            {
              "ID": 11,
              "ds": 2,
              "type": 2,
              "name": "hurlsrc1"
            },
            {
              "ID": 12,
              "ds": 2,
              "type": 2,
              "name": "hurlsrc2"
            }
          ],
          "destination": [
            {
              "ID": 7,
              "ds": 1,
              "type": 1,
              "name": "hurltestdst"
            }
          ],
          "goto": false,
          "matchers": null
        }
      ],
      "policy": "DROP"
    },
    {
      "name": "FORWARD",
      "rules": [],
      "policy": "DROP"
    },
    {
      "name": "OUTPUT",
      "rules": [],
      "policy": "DROP"
    }
  ]
