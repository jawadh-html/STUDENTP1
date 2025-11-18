package main

import "fmt"

func main() {

    var marks []int

    var n, mark int
    
    
    fmt.Print("Enter number of students: ")
    fmt.Scan(&n)
    
    
    for i := 0; i < n; i++ {

        fmt.Printf("Enter mark for student %d: ", i+1)

        fmt.Scan(&mark)

        marks = append(marks, mark)

    }
    
   
    highest := marks[0]

    lowest := marks[0]

    sum := 0
    
    for _, m := range marks {

        if m > highest {

            highest = m

        }

        if m < lowest {

            lowest = m

        }

        sum += m

    }
    average := float64(sum) / float64(len(marks))
    
    
    fmt.Println("\n====== RESULTS ======")

    fmt.Printf("All marks: %v\n", marks)

    fmt.Printf("Highest mark: %d\n", highest)

    fmt.Printf("Lowest mark: %d\n", lowest)

    fmt.Printf("Average mark: %.2f\n", average)
	
}