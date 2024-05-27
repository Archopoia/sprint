# Find and show everything that starts with an 'a'
# `find .` starts the search in the current directory
# `-type f` files only
# `-type d` directories only
# `-name 'a*'` matches any name starting with 'a'
echo "Files starting with 'a':"
find . -type f -name 'a*'   # Find files starting with 'a'
find . -type d -name 'a*'   # Find directories starting with 'a'

# Find and show all the files ending with 'z'
# `find .` starts the search in the current directory
# `-type f` files only
# `-name '*z'`  matches any name ending with 'z'
echo "Files ending with 'z':"
find . -type f -name '*z'   # Find files ending with 'z'

# Find and show all files starting with 'z' and ending with 'a'
# `find .` starts the search in the current directory
# `-type f` files only
# `-name 'z*a'`  matches any name starting with 'z' and ending with 'a'
echo "Files starting with 'z' and ending with 'a':"
find . -type f -name 'z*a'  # Find files starting with 'z' and ending with 'a'
