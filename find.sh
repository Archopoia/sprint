# Find everything starting with 'a', files ending with 'z', and files starting with 'z' and ending with 'a'
find . \( -name 'a*' -o -name '*z' -o -name 'z*a' \) -print | sort