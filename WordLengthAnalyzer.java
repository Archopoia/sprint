package sprint;

import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class WordLengthAnalyzer {
    public Map<Integer, Integer> analyzeWordLengths(List<String> words) {
        Map<Integer, Integer> wordLengthCount = new HashMap<>();
        
        for (String word : words) {
            int wordLength = word.length();
            wordLengthCount.put(wordLength, wordLengthCount.getOrDefault(wordLength, 0) + 1);
        }
        
        return wordLengthCount;
    }
}
