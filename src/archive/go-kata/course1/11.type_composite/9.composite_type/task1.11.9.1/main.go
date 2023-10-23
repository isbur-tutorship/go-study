package main

import "fmt"

type OrganicWorld interface { 
    Live() 
} 

// Cell Определение интерфейса для клеточных организмов 
type Cell interface { 
    OrganicWorld 
    Grow() 
    Divide() Cell
}


// NonCellular Определение интерфейса для неклеточных организмов 
type NonCellular interface { 
    OrganicWorld 
    Infect() 
    Replicate() NonCellular
}

// Prokaryote Определение интерфейса для домена прокариотов 
type Prokaryote interface { 
    Cell 
    ProduceToxins() 
}

// Eukaryote Определение интерфейса для домена эукариотов 
type Eukaryote interface { 
    Cell 
    CloneGenome() 
}

// Animal Определение интерфейса для царства животных 
type Animal interface { 
    Eukaryote 
    Move() 
    Eat() 
}

// Fungus Определение интерфейса для царства грибов 
type Fungus interface { 
    Eukaryote 
    GrowSpores() 
}

// Plant Определение интерфейса для царства растений 
type Plant interface { 
    Eukaryote 
    Photosynthesize() 
}

// Bacteria Определение интерфейса для царства бактерий 
type Bacteria interface { 
    Prokaryote 
}

// Archaea Определение интерфейса для царства архей 
type Archaea interface { 
    Prokaryote 
}

// Virus Определение интерфейса для вирусов 
type Virus interface { 
    NonCellular 
}

// AnimalCat Пример реализации интерфейса для животной клетки
type AnimalCat struct { 
    AnimalEukaryote 
}

func (ac *AnimalCat) Move() { 
    fmt.Println("Animal cell is moving") 
}

func (ac *AnimalCat) Eat() { 
    fmt.Println("Animal cell is eating") 
}

type AnimalEukaryote struct { 
    Cell 
}

func (acc *AnimalEukaryote) CloneGenome() { 
    fmt.Println("Animal cell is cloning genome") 
}

// InfluenzaVirus Пример реализации интерфейса для вируса гриппа 
type InfluenzaVirus struct{}

func (iv *InfluenzaVirus) Live() { 
    fmt.Println("Influenza virus is living") 
}

func (iv *InfluenzaVirus) Infect() { 
    fmt.Println("Influenza virus is infecting") 
}

func (iv *InfluenzaVirus) Replicate() NonCellular {
    fmt.Println("Influenza virus is replicating") 
    return &InfluenzaVirus{} 
}

type AnimalCell struct { 
    OrganicWorld 
}

func (c *AnimalCell) Live() { 
    fmt.Println("Cell is living") 
}

func (c *AnimalCell) Grow() { 
    fmt.Println("Cell is growing") 
}

func (c *AnimalCell) Divide() Cell { 
    fmt.Println("Cell is dividing") 
    return &AnimalCell{} 
}

/*
func main() {
    // Пример использования интерфейсов
    var cell Cell = &AnimalCat{
        AnimalEukaryote{
            &AnimalCell{},
        },
    }
    cell.Grow()
    newCell := cell.Divide()
    fmt.Println(newCell)

    var nonCell NonCellular = &InfluenzaVirus{}
    nonCell.Infect()
    newNonCell := nonCell.Replicate()
    fmt.Println(newNonCell)
}
*/

func main(){}