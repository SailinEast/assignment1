# Assignment 1 - Go Basics

## How to run

From the project root:
```bash
go test ./...
go run .
```
or compile with
```bash
go build
```
and run the executable

## Samples
### Exercise 1
```text
=== LIBRARY ===
1. Add a book; 2. Borrow; 3. Return; 4. List available; 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Added book 'The Go Programming Language'.

=== LIBRARY ===
1. Add a book; 2. Borrow; 3. Return; 4. List available; 0. Back
> 1
ID: B1
Title: Duplicate
Author: Copycat
Error: book with id 'B1' already exists

=== LIBRARY ===
1. Add a book; 2. Borrow; 3. Return; 4. List available; 0. Back
> 2
ID: B7
Error: book with id 'B7' does not exist
```

### Exercise 2
```text
Rectangle  area:      42.46 perimeter:      32.16
Circle     area:       1.77 perimeter:       4.71
Square     area:   20408.12 perimeter:     571.43
Triangle   area:       6.00 perimeter:      12.00
```

### Exercise 3
```text
Employee (John): ID=1, Type=Full, Monthly Salary=6767.00
Employee (Jane): ID=2, Type=Part, Hourly Rate=6.76, Hours Worked=67.00
```

### Exercise 4
```text
=== BANK ===
1. Deposit; 2. Withdraw; 3. Balance; 4. Transaction history; 0. Back
> 1
Amount to deposit: 123
Deposited 123.00. New balance: 190.00

=== BANK ===
1. Deposit; 2. Withdraw; 3. Balance; 4. Transaction history; 0. Back
> 2
Amount to withdraw: 67.67
Withdrew 67.67. Balance left: 122.33

=== BANK ===
1. Deposit; 2. Withdraw; 3. Balance; 4. Transaction history; 0. Back
> 3
[AM0GU5-Sussus Amogus] Account balance: 122.33

=== BANK ===
1. Deposit; 2. Withdraw; 3. Balance; 4. Transaction history; 0. Back
> 4
[AM0GU5-Sussus Amogus] Transaction history:
1. Deposit: 123.00
2. Withdraw: 67.67
```