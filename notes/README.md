# Notes Tool

This command-line tool allows users to manage short single-line notes. Users can create collections of notes, view them, add new notes, or remove existing notes. Each collection is stored in a plain text file named after the collection, ensuring notes persist between runs of the tool.

## Features

- Create and manage note collections.
- Display notes from a collection.
- Add new notes to a collection.
- Delete notes from a collection.

## Usage

```
$ ./notestool [collection_name]
```

# Examples

## Creating or Managing a Collection

To create or manage a collection named coding_ideas:

```
$ ./notestool coding_ideas
```
If no argument is provided, more than one argument is given, or "help" is provided, the tool will display a brief help message:

```
$ ./notestool
Usage: ./notestool [TAG]
```

## Tool Menu

After starting the tool with a valid collection name, you will be greeted and presented with the following menu:

markdown
Welcome to the notes tool!

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
You can perform operations by selecting the corresponding number.

## Displaying Notes

To display all notes in the collection:

Select operation:
1. Show notes.

Notes:
001 - note one
002 - note two
## Adding a Note

To add a new note to the collection:

mathematica
Select operation:
2. Add a note.

Enter the note text:
note three
## Deleting a Note

To delete a note from the collection by its number:

mathematica
Select operation:
3. Delete a note.

Enter the number of note to remove or 0 to cancel:
3
## Data Storage

Each collection is stored as a plain text file named after the collection.
Notes are stored in separate rows within the file.
If the collection file does not exist, it will be created.
Notes persist between runs of the tool, ensuring that your notes are saved and loaded correctly.
## Error Handling

The tool handles errors appropriately during file operations, providing feedback to the user if an error occurs while loading or saving notes.

## Example Usage Walkthrough

Here is an example walkthrough of using the tool with a collection named testtag:

```
$ ./notestool testtag
```
Welcome to the notes tool!

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1

Notes:
001 - note one
002 - note two

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
2

Enter the note text:
note three

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1

Notes:
001 - note one
002 - note two
003 - note three

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
3

Enter the number of note to remove or 0 to cancel:
3

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
1

Notes:
001 - note one
002 - note two

Select operation:
1. Show notes.
2. Add a note.
3. Delete a note.
4. Exit.
4
## Conclusion

The Notes Tool provides a simple and effective way to manage single-line notes from the command line, ensuring your notes are always accessible and easy to manage. By following the instructions and examples provided, you can quickly start using the tool to organize your thoughts and ideas.