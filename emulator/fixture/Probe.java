import javax.microedition.midlet.MIDlet;
import javax.microedition.io.*;
import javax.microedition.lcdui.*;

public class Probe extends MIDlet {
    public void startApp() {
        new Thread(new Runnable(){public void run(){
          try{
            for(String address:new String[]{"http://example.com/plain","https://example.com/secure"}){
              HttpConnection c=(HttpConnection)Connector.open(address);
              if(c.getResponseCode()!=200||c.openInputStream().read()!='Z')return;
              c.close();
              Thread.sleep(900);
            }
            SocketConnection c=(SocketConnection)Connector.open("socket://example.com:9090");
            c.openOutputStream().write('Z');c.close();
          }catch(Exception failure){failure.printStackTrace();}
        }}).start();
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
