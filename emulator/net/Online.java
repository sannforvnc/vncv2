package javax.microedition.io;

import java.io.*;
import java.net.*;
import java.lang.reflect.*;
import javax.net.ssl.HttpsURLConnection;

// Adapter for the pinned FreeJ2ME interfaces. Only the loopback broker
// is reachable inside the container. It checks destinations independently.
final class Online implements InvocationHandler {
    private final URL url;
    private final HttpURLConnection http;
    private final Socket socket;
    private static final int timeout = 12000;
    private static final InetSocketAddress broker = new InetSocketAddress("127.0.0.1", 18080);

    static Connection open(String name) throws IOException {
        Online handler = new Online(name);
        Class<?> type = handler.socket != null ? SocketConnection.class :
            handler.http instanceof HttpsURLConnection ? HttpsConnection.class : HttpConnection.class;
        return (Connection) java.lang.reflect.Proxy.newProxyInstance(Online.class.getClassLoader(), new Class<?>[]{type}, handler);
    }

    private Online(String name) throws IOException {
        if (name.startsWith("socket://")) {
            URI uri = URI.create(name);
            if (uri.getHost()==null || uri.getPort()<1) throw new IOException("Address required");
            url=null; http=null;
            socket=new Socket();
            socket.connect(broker, timeout);
            socket.setSoTimeout(timeout);
            String target=uri.getHost()+":"+uri.getPort();
            socket.getOutputStream().write(("CONNECT "+target+" HTTP/1.1\r\nHost: "+target+"\r\n\r\n").getBytes("US-ASCII"));
            DataInputStream in=new DataInputStream(socket.getInputStream());
            if (!"HTTP/1.1 200 OK".equals(in.readLine()) || !"".equals(in.readLine())) {
                socket.close(); throw new IOException("Denied");
            }
        } else {
            socket=null;
            url=new URL(name);
            if (!url.getProtocol().equals("http") && !url.getProtocol().equals("https")) throw new IOException("Unsupported protocol");
            http=(HttpURLConnection)url.openConnection(new java.net.Proxy(java.net.Proxy.Type.HTTP,broker));
            http.setInstanceFollowRedirects(false);
            http.setConnectTimeout(timeout);
            http.setReadTimeout(timeout);
            http.setRequestProperty("Connection","close");
            http.setDoOutput(true);
        }
    }

    public Object invoke(Object proxy,Method m,Object[] args) throws Throwable {
        String method=m.getName();
        switch(method){
            case "close": if(socket!=null)socket.close();else http.disconnect();return null;
            case "openInputStream":case "openDataInputStream":
                return new DataInputStream(socket!=null?socket.getInputStream():http.getInputStream());
            case "openOutputStream":case "openDataOutputStream":
                return new DataOutputStream(socket!=null?socket.getOutputStream():http.getOutputStream());
            case "getURL":return url.toString();
            case "getType":return http.getContentType();
            case "getLength":return http.getContentLengthLong();
            case "getEncoding":return http.getContentEncoding();
            case "getPort":return socket!=null?socket.getPort():(url.getPort()<0?url.getDefaultPort():url.getPort());
            case "getProtocol":case "getHost":case "getFile":case "getRef":case "getQuery":
                return URL.class.getMethod(method).invoke(url);
            default:
                if(socket!=null)throw new UnsupportedOperationException(method);
                try{return HttpURLConnection.class.getMethod(method,m.getParameterTypes()).invoke(http,args);}
                catch(InvocationTargetException e){throw e.getCause();}
        }
    }
}
