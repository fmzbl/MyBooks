CREATE DATABASE myBooks;

CREATE TABLE myBooks.books (
	title varchar(255) NOT NULL,
	author varchar(255) NOT NULL,
	editorial varchar(255) NOT NULL,
	img varchar(255) NULL,
	id INT auto_increment NOT NULL,
	CONSTRAINT id PRIMARY KEY (id)
);