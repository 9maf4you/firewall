#Add policy
POST http://127.0.0.1:8080/api/v1/permission/policy/
Content-Type: application/json
{
    "subject": "usergroup1", 
    "object": "dst1", 
    "action": "read"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/permission/policy/
Content-Type: application/json
{
    "subject": "usergroup1", 
    "object": "dst1", 
    "action": "delete"
}
HTTP 200


POST http://127.0.0.1:8080/api/v1/permission/user2role/
Content-Type: application/json
{
    "user": "user1", 
    "role": "usergroup1"
}
HTTP 200

POST http://127.0.0.1:8080/api/v1/permission/resource2group/
Content-Type: application/json
{
    "resource": "dst1", 
    "group": "resourcegroup1"
}
HTTP 200


