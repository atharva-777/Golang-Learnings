# web-echo

Small HTTP server that echoes request bodies on POST to `/echo`.

Run:
```powershell
Set-Location 'D:\Gihub Projects\Golang\web-echo'
go run .
```

Then test:
```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/echo -Body 'hello'
```
