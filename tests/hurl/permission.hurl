#Add policy
POST http://127.0.0.1:8080/api/v1/permission/policy/
Content-Type: application/json
{
    "subject": "cloud-ugrp", 
    "object": "cloud-resource-1", 
    "action": "read"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/permission/user2role/
Content-Type: application/json
{
    "user": "nsekachev", 
    "role": "cloud-ugrp"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/permission/resource2group/
Content-Type: application/json
{
    "resource": "c-vm-1", 
    "group": "cloud-resource-1"
}
HTTP 200


