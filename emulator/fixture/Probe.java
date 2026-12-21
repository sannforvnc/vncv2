import javax.microedition.midlet.MIDlet;
import javax.microedition.lcdui.*;

public class Probe extends MIDlet {
    public void startApp() {
        Display.getDisplay(this).setCurrent(new Canvas() {
            private boolean pressed;
            public void keyPressed(int k) { pressed = true; repaint(); }
            public void keyReleased(int k) { pressed = false; repaint(); }
            protected void paint(Graphics g) {
                g.setColor(pressed ? 0x33dd77 : 0x6644ee);
                g.fillRect(0,0,getWidth(),getHeight());
                g.setColor(0xffffff);
                g.drawString("ZetaCloud",30,50,Graphics.TOP|Graphics.LEFT);
            }
        });
    }
    public void pauseApp() {}
    public void destroyApp(boolean unconditional) {}
}
