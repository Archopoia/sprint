package sprint;

import java.util.ArrayList;
import java.util.List;

public class Combinations {
    
    public List<String> combN(int n) {
        List<String> result = new ArrayList<>();
        backtrack(result, "", 0, 0, n);
        return result;
    }
    
    private void backtrack(List<String> result, String temp, int start, int depth, int n) {
        if (depth == n) {
            result.add(temp);
            return;
        }
        
        for (int i = start; i <= 9; i++) {
            backtrack(result, temp + i, i + 1, depth + 1, n);
        }
    }
}
