#!/bin/bash

# Find and show everything that starts with an 'a'
# `find .` starts the search in the current directory
# `-name 'a*'` specifies the name pattern, where `a*` matches any name starting with 'a'
# `-print` prints the full path of each matching file or directory
echo "Files and directories starting with 'a':"
find . -name 'a*' -print

# Find and show all files and directories ending with 'z'
# `find .` starts the search in the current directory
# `-name '*z'` specifies the name pattern, where `*z` matches any name ending with 'z'
# `-print` prints the full path of each matching file or directory
echo "Files and directories ending with 'z':"
find . -name '*z' -print

# Find and show all files and directories starting with 'z' and ending with 'a'
# `find .` starts the search in the current directory
# `-name 'z*a'` specifies the name pattern, where `z*a` matches any name starting with 'z' and ending with 'a'
# `-print` prints the full path of each matching file or directory
echo "Files and directories starting with 'z' and ending with 'a':"
find . -name 'z*a' -print

# Combine all results and sort them
echo "All combined and sorted results:"
{ find . -name 'a*' -print; find . -name '*z' -print; find . -name 'z*a' -print; } | sort
