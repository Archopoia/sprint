package sprint;

import java.util.List;
import java.util.stream.Collectors;

public class StreamPolice {

    public List<Integer> processNumbers(List<Integer> numbers) {
        return numbers.stream()
                .filter(n -> n >= 0) // Filter out negative numbers
                .filter(n -> !(n % 5 == 0 && n % 10 != 0)) // Filter out numbers divisible by 5 but not by 10
                .collect(Collectors.toList()); // Collect the remaining numbers into a new list
    }
}
