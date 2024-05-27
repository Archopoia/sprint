#!/bin/bash

# Use ls to list directory contents:
# -p: append a '/' to directory names
# -t: sort by modification time (most recent first)
# --ignore=".*": ignore hidden files (those starting with a dot)
# Use tr to replace newlines (\n) with commas + spaces
# Use sed to remove the trailing comma and space at the end of the list
#sed 's/, $//'
ls -p -t -A --ignore=".*" | tr '\n' ', '

