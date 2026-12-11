package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    tv := &SamsungTV{
        status: true,
        model:  "Samsung XL-100500",
    }
    tv.SamsungHub() // SamsungHub
    a, b, c := testOneStruct(tv)
    assert.Equal(t, "Samsung XL-100500", a)
    assert.Equal(t, false, b)
    assert.Equal(t, true, c)
    
    tv2 := &LgTV{true, "Samsung XL-100500"}
    testOneStruct(tv2)
    tv2.LGHub()
}

func testOneStruct(tv TVer) (string, bool, bool) {
    
    b := tv.GetModel() // Samsung XL-100500
    tv.switchOFF()
    c := tv.GetStatus() // false
    tv.switchOn() // true
    d := tv.GetStatus()
    return b, c, d
}