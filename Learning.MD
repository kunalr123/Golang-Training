Day 01 
- main should be main - no changes 
- go.dev - std library - docs 
- SET GOOS= windows / linux 
- fmt.println(a ..any)

command 
- go run main.go  - run
- go build main.go - bserve executable

-- Lab02
- any one variable should be new not all, left side of :=
- integaer pe string or vice versa ,assign nahi kar sakte - value erroe pe show karega
- if declared assign a value - mandatory 
- func pe bol do ki kya return karna hai, string ya int sab func test() string {}


--Lab03,04
- sum,_ -- for not using seocnd wlaa
- multiple returns

-- first alphabet of function -capital - public
-- Args - prints all cmd line arguments 
-- A Tour of GO 

-- Bloat Factor - how many lines for if that right

- defer - called at last of the function - prints at last 
- recover - like a catch - error handled 




- []int{2,34,5}
- s := make([]int,i)  -- both are slices 



--method called n main we dont know from which intrface it is coming
-- stringer is a type that describe itself as a string. fmt package look for the nterface


-go mod  init name - go.mod file created
-go mod tidy - check all files for external dependency, download in GOPATH, extra file go.sum and aslo modify go.mod

go run . - run from folders, all files

- exe file must be in config only while executing
  config and exe file both in same 


- wg.Done should be in each function of main when calling