import requests
import json
import sys


def add_book(host):
    book = {}
    book["title"] = input("Title: ")
    book["author"] = input("Author: ")
    book["editorial"] = input("Editorial: ")
    
    url = f"{host}/addbook"
    headers = {
        "Content-Type": "aplication/json"
    }

    json_book = json.dumps(book)

    try:
        res = requests.post(url=url, data=json_book)
        print(res.text)
    except:
        print("Sorry, there was an error")        


def get_books(host):
    url = f"{host}/getbooks"
    res = requests.get(url)
    return res.json()


def del_book(host):
    id = int(input("ID: "))
    url = f"{host}/delbook"

    json_id = json.dumps({"id": id})

    try:
        res = requests.post(url=url, data=json_id)
        print(res.text)
    except:
        print("Sorry, there was an error")
        

def update_book(host):
    book = {}
    book["id"] = int(input("ID: "))
    book["title"] = input("New title: ")
    book["author"] = input("New athor: ")
    book["editorial"] = input("New editorial: ")

    url = f"{host}/updatebook"
    headers = {
        "Content-Type": "aplication/json"
    }

    json_book = json.dumps(book)

    try:
        res = requests.post(url=url, headers=headers, data=json_book)
        print(res.text)
    except:
        print("Sorry, there was an error")

def find_book(host):
    books = get_books(host)

    title = input("Title: ")

    for book in books:
        if book["title"] != title:
            continue
        else:
            print(f'\n{book["id"]} | {book["title"]} | {book["author"]} | {book["editorial"]}')
            return
    print(f"The Book: {title} is not in the database")
    

def list_books(host):
    books = get_books(host)

    print("id | title | company | email | editorial")
    print("*" * 50)

    try:
        for book in books:
            print("{id} | {title} | {author} | {editorial}".format(
                id=book["id"],
                title=book["title"],
                author=book["author"],
                editorial=book["editorial"],))
    except:
        pass    
        

def main():
    host = "http://localhost:5000"
    commands = """Commands:

        exit: Exit program
        add: Add a new book
        del: Delete a book by ID
        update: Update a book
        list: Print all books
        find: search a book by title
        help: Show commands"""

    print("\n\nMYBOOKS\n\n")
    print(commands)

    while 1:
        inp = input("\n$ ").lower()

        if inp == "exit":
            sys.exit()
        elif inp == "add":
            add_book(host)
        elif inp == "del":
            del_book(host)
        elif inp == "update":
            update_book(host)
        elif inp == "list":
            list_books(host)
        elif inp == "find":
            find_book(host)
        elif inp == "help":
            print(commands)
        else:
            print("Not valid command")

    
if __name__ == "__main__":
    main()
