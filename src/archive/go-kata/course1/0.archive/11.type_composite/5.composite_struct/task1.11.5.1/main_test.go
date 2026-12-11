package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/brianvoe/gofakeit/v6"
)

func TestMain(t *testing.T) {
    users := []User{
    	{"Bart Beatty",  52},
    	{"Lina Carroll",  44},
    	{"Hollis Dickens",  37},
    	{"Marc Murphy",  28},
    	{"Adelia Metz",  52},
    	{"Ariane Rice",  58},
    	{"Briana Bauch",  33},
    	{"Jarod Wolff",  27},
    	{"Talia Hudson",  23},
    	{"Gerda Rosenbaum",  29},
    }
    gofakeit.Seed(1)
    assert.Equal(t, users, getUsers())
    assert.Equal(t, "Имя: Bart Beatty, Возраст: 52\nИмя: Lina Carroll, Возраст: 44\nИмя: Hollis Dickens, Возраст: 37\nИмя: Marc Murphy, Возраст: 28\nИмя: Adelia Metz, Возраст: 52\nИмя: Ariane Rice, Возраст: 58\nИмя: Briana Bauch, Возраст: 33\nИмя: Jarod Wolff, Возраст: 27\nИмя: Talia Hudson, Возраст: 23\nИмя: Gerda Rosenbaum, Возраст: 29\n", preparePrint(users))
}