# SMS Postman collection

Import these into Postman for the **latest SMS API** (JWT auth + protected student CRUD).

| File | Use |
| --- | --- |
| [SMS.postman_collection.json](SMS.postman_collection.json) | Full request set |
| [SMS.local.postman_environment.json](SMS.local.postman_environment.json) | `baseUrl` = `http://localhost:8080` |
| [SMS.railway.postman_environment.json](SMS.railway.postman_environment.json) | Railway production URL |

## Import

1. Postman → **Import** → select the three JSON files.  
2. Select environment **SMS Local** or **SMS Railway**.  
3. If Railway URL differs, edit `baseUrl` in that environment (copy from Railway → service → public domain).

## Suggested order

1. **Health**  
2. **Register** (skip if user already exists → 409 is OK)  
3. **Login (saves token)** — test script writes `token`  
4. **List students WITHOUT token** — expect **401**  
5. **Create / List / Get / Update / Delete** students — Bearer attached automatically  

## Notes

- Date of birth: `YYYY-MM-DD` (e.g. `1906-12-09`).  
- Collection auth is Bearer `{{token}}`; public requests override with no auth.  
- Frontend Students page may still be a stub — Postman is the reliable CRUD path until that UI is built.
