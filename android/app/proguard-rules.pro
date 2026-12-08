# The RDP library (rdp/src/lib.rs) finds these by their names.
-keep class app.linager.android.data.RdpNative { *; }
-keep class * implements app.linager.android.data.RdpCallback {
    public void send(byte[]);
    public void connected(int, int);
    public void frame(int, int, int, int, byte[]);
    public void ended(java.lang.String);
}

# Conscrypt: its native library finds classes and members by their names; the rest it mentions is not on a phone.
-keep class org.conscrypt.** { *; }
-dontwarn org.conscrypt.**
