package sprint;

import java.time.LocalDate;
import java.time.DayOfWeek;

public class WeekendCalculator {
    public long countWeekendDays(LocalDate startDate, LocalDate endDate) {
        long weekendDays = 0;
        LocalDate currentDate = startDate;

        // Ensure the loop runs from startDate to endDate
        while (!currentDate.isAfter(endDate)) {
            // Check if the current date is Saturday or Sunday
            if (currentDate.getDayOfWeek() == DayOfWeek.SATURDAY || currentDate.getDayOfWeek() == DayOfWeek.SUNDAY) {
                weekendDays++;
            }
            currentDate = currentDate.plusDays(1);
        }

        return weekendDays;
    }
}
