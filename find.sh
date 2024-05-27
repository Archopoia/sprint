# Find and show everything that starts with an 'a'
# `-name 'a*'` `a*` matches any name starting with 'a'
echo "Files and directories starting with 'a':"
find . -name 'a*' | sort

# Find and show all the files ending with 'z'
# `-name '*z'`  matches any name ending with 'z'
echo "Files and directories ending with 'z':"
find . -name '*z' | sort

# Find and show all files starting with 'z' and ending with 'a'
# `-name 'z*a'`  matches any name starting with 'z' and ending with 'a'
echo "Files and directories starting with 'z' and ending with 'a':"
find . -name 'z*a' | sort