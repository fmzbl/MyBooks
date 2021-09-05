# MyBooks

MyBooks is a simple books collection management system. It uses Go for the API that connects with a MariaDB database, and Python for the client application. 

## Try it out 

1. Clon the repository.

```bash
$ git clone https://github.com/FacuEspresso/MyBooks.git 
```
2. Connect to your MariaDB Monitor. 
```bash
$ mariadb -u root -p 
```
Now, run the queries at the script.sql file to create the database and the table needed by the program.

3. Go to the API directory, install dependencies and run de server. 
```bash
cd myBooksAPI
go get myBooksAPI
go run myBooksAPI
```
(You may have to change the line 14 at the main.go file with your proper data).  
```go
db, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/myBooks")
```
4. Finally, in another terminal window, run the client.py file.
```bash
$ python3 client.py
```
