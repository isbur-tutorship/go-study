package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    map1 := map[string]int{"apple": 3, "banana": 2}
    map2 := map[string]int{"orange": 5, "grape": 4}
    mergedMap := mergeMaps(map1, map2)
    must := map[string]int{
        "apple": 3,
        "banana": 2,
        "orange": 5,
        "grape": 4,
    }
    assert.Equal(t, must, mergedMap)
    main()
}