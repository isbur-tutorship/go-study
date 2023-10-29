module go-kata

go 1.19

replace go-kata/task1.12.2.1 v0.0.0 => ./course1/12.package/2.package_local/task1.12.2.1

require(
    go-kata/task1.12.2.1 v0.0.0
)

require (
	github.com/brianvoe/gofakeit/v6 v6.23.2
	github.com/icrowley/fake v0.0.0-20221112152111-d7b7e2276db2
	github.com/mattevans/dinero v0.8.0
	github.com/mewzax/gocolors v0.0.0-20221019142406-54bd99dc8314
	github.com/shopspring/decimal v1.3.1
	github.com/stretchr/testify v1.8.4
)

require (
	github.com/corpix/uarand v0.0.0-20170723150923-031be390f409 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/patrickmn/go-cache v2.1.0+incompatible // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
