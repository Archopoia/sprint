#!/bin/bash

# Use ls to list directory contents:
# -p: append a '/' to directory names
# -t: sort by modification time (most recent first)
# --time=atime: sort by access time instead of modification time
# --ignore=".*": ignore hidden files (those starting with a dot)
ls -pt --time=atime --ignore=".*" | \
# Use tr to replace newlines with commas and spaces
tr '\n' ', ' | \
# Use sed to remove the trailing comma and space at the end of the list
sed 's/, $//'
