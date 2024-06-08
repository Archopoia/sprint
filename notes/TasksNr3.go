

package main

import (
    "bufio"
    "fmt"
    "os"
)


// 1. File Reading and Writing
// Implement functions to read notes from the file into memory:

// Read notes from the file into memory
func loadNotes(filePath string) ([]string, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var notes []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        notes = append(notes, scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        return nil, err
    }
    return notes, nil
}

// Write notes from memory to the file
func saveNotes(filePath string, notes []string) error {
    file, err := os.Create(filePath)
    if err != nil {
        return err
    }
    defer file.Close()

    writer := bufio.NewWriter(file)
    for _, note := range notes {
        _, err := writer.WriteString(note + "\n")
        if err != nil {
            return err
        }
    }

    err = writer.Flush()
    if err != nil {
        return err
    }
    return nil
}


// 2. Data Persistence
// Ensure that notes are correctly saved to the file whenever changes are made (adding or deleting notes):
// When adding or deleting notes, make sure to call saveNotes to persist changes to the file.

// Add a note to the collection
func addNote() {
    fmt.Println("Enter the note text:")
    var noteText string
    fmt.Scanln(&noteText)

    notes = append(notes, noteText)
    err := saveNotes(filePath, notes)
    if err != nil {
        fmt.Println("Error saving note:", err)
    }
}

// Delete a note from the collection by its number
func deleteNote() {
    fmt.Println("Enter the number of note to remove or 0 to cancel:")
    var noteNumber int
    fmt.Scan(&noteNumber)
    if noteNumber == 0 {
        return
    }
    if noteNumber > 0 && noteNumber <= len(notes) {
        notes = append(notes[:noteNumber-1], notes[noteNumber:]...)
        err := saveNotes(filePath, notes)
        if err != nil {
            fmt.Println("Error deleting note:", err)
        }
    } else {
        fmt.Println("Invalid note number.")
    }
}


// 3. Error Handling
// Implement error handling for file operations to ensure data integrity:
// Make sure to handle errors appropriately when reading from or writing to files, providing feedback to the user.

func main() {
    if len(os.Args) != 2 || os.Args[1] == "help" {
        fmt.Println("Usage: ./notestool [TAG]")
        return
    }

    collection := os.Args[1]
    filePath := collection + ".txt"

    notes, err := loadNotes(filePath)
    if err != nil && !os.IsNotExist(err) {
        fmt.Println("Error loading notes:", err)
        return
    }

    for {
        showMenu()
        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            displayNotes(notes)
        case 2:
            addNote()
        case 3:
            deleteNote()
        case 4:
            fmt.Println("Exiting...")
            return
        default:
            fmt.Println("Invalid choice, please try again.")
        }
    }
}