# Note the first argument received. Assigns it to loop_count
loop_count=$1

# Limit the loop count to 100 if it's greater (-gt) than 100
if [ "$loop_count" -gt 100 ]; then
  loop_count=100
fi

# Loop the specified number of times. Starts from 1 to loop_count
# (()) makes things arithmetic
#i=1 sets the step i at 1
# Loop continues if i is less than or equal to loop_count.
#After each loop then add 1 (++) to i
for ((i=1; i<=loop_count; i++))
#do/done = Beginning/End
do
#$i prints the current number + message
  echo "$i times I've printed huguesdepingon"
done