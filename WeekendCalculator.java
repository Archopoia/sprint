package sprint;

import java.time.LocalDate;
import java.time.temporal.ChronoUnit;

public class WeekendCalculator {
    public long countWeekendDays(LocalDate startDate, LocalDate endDate) {
        long weekendDays = 0;
        LocalDate currentDate = startDate;

        while (!currentDate.isAfter(endDate)) {
            if (currentDate.getDayOfWeek().equals(LocalDate.of(currentDate.getYear(), currentDate.getMonth(), 1).getDayOfWeek()) || 
                currentDate.getDayOfWeek().equals(LocalDate.of(currentDate.getYear(), currentDate.getMonth(), 2).getDayOfWeek())) {
                weekendDays++;
            }
            currentDate = currentDate.plusDays(1);
        }

        return weekendDays;
    }
}
