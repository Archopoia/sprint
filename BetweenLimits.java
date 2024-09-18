package sprint;

public class BetweenLimits {

  public String findRange(char from, char to) {
      // Ensure 'from' is less than 'to'
      if (from > to) {
          char temp = from;
          from = to;
          to = temp;
      }
      StringBuilder result = new StringBuilder();
      // Append characters between 'from' and 'to'
      for (char c = (char)(from + 1); c < to; c++) {
          result.append(c);
      }
      return result.toString();
  }

}
