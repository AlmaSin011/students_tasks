public class StopThread {

    private boolean stop = false;

    public void run() throws InterruptedException {

        Thread worker = new Thread(() -> {

            while (!stop) {
            }

            System.out.println("Stopped");
        });

        worker.start();

        Thread.sleep(1000);

        stop = true;
    }

    public static void main(String[] args) throws Exception {
        new StopThread().run();
    }
}