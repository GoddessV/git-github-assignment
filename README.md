# git-github-assignment

A simple Go calculator built for the ITE215 Week 8 assignment to practice Git and GitHub: commits, branches, pull requests, and merging.

## About the Project

The program asks the user for two integers and then shows:

- **Sum** (addition)
- **Difference** (subtraction)
- **Product** (multiplication)
- **Quotient** (division, shown with two decimal places)

If the second number is 0, the program prints a message instead of trying to divide by zero.

## Requirements

- [Go](https://go.dev/dl/) 1.18 or newer

## How to Set Up and Run

1. Clone the repository:
   ```
   git clone https://github.com/GoddessV/git-github-assignment.git
   ```
2. Move into the project folder:
   ```
   cd git-github-assignment
   ```
3. Run the program:
   ```
   go run main.go
   ```
4. Enter two integers when prompted.

## Example Output

```
=== Simple Go Calculator ===
Enter the first integer: 12
Enter the second integer: 5
Sum: 12 + 5 = 17
Difference: 12 - 5 = 7
Product: 12 * 5 = 60
Quotient: 12 / 5 = 2.40
```

## Git Workflow Used

1. Created the repository and made the initial commit with a calculator that adds two integers.
2. Created `feature-branch` and added subtraction, multiplication, and division.
3. Opened [Pull Request #1](https://github.com/GoddessV/git-github-assignment/pull/1) to merge `feature-branch` into `main`, with a description of the changes.
4. Merged the pull request into `main`.
5. Updated this README with project details.

## Author

Venus Verges
