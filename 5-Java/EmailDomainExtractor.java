package sprint;

import java.util.List;
import java.util.stream.Collectors;

public class EmailDomainExtractor {
    
    public List<String> extractDomains(List<String> emails) {
        return emails.stream()
                .filter(email -> email.matches("[^@]+@[^@]+\\.[a-zA-Z]+"))
                .map(email -> email.toLowerCase().split("@")[1])
                .distinct()
                .collect(Collectors.toList());
    }
}
