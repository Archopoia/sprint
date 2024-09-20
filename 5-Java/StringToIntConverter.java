package sprint;

import java.util.List;
import java.util.stream.Collectors;

public class StringToIntConverter {
    
    public List<Integer> convertStringListToIntList(List<String> input) {
        List<Integer> result = input.stream()
                                    .map(str -> {
                                        try {
                                            return Integer.parseInt(str);
                                        } catch (NumberFormatException e) {
                                            // handle invalid strings here if needed
                                            return 0;
                                        }
                                    })
                                    .collect(Collectors.toList());

        return result;
    }
}
