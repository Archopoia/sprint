package sprint;

public class BasicCalc {

  public int doOperation(int a, char op, int b) {
      switch (op) {
          case '+':
              return a + b;
          case '-':
              return a - b;
          case '*':
              return a * b;
          case '/':
              if (b == 0) return 0; // Handle division by zero
              return a / b;
          case '%':
              if (b == 0) return 0; // Handle modulo by zero
              return a % b;
          default:
              return 0; // Invalid
      }
  }

}
