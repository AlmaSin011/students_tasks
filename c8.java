public class Example {

    public synchronized void first() {

        second();
    }

    public synchronized void second() {

        System.out.println("Hello");
    }
}