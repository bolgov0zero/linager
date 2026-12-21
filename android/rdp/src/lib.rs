//! The RDP core of ios/rdp for Android: the C interface of the core (include/linager_rdp.h) behind the native methods of
//! `app.linager.android.data.RdpNative`. The callbacks of the core go to an object of `RdpCallback` on the thread of the session.
use std::ffi::{c_char, c_int, c_void, CStr, CString};

use jni::objects::{GlobalRef, JByteArray, JClass, JObject, JString, JValue};
use jni::sys::{jboolean, jint, jlong};
use jni::{JNIEnv, JavaVM};
use linager_rdp::ffi::*;

struct Context {
    vm: JavaVM,
    callback: GlobalRef,
}

struct Handle {
    session: *mut LrdpSession,
    context: *mut Context,
}

/// Runs a call into Java from the thread of the session; an exception there is dropped, it must not stay pending on a native thread.
fn call(user: *mut c_void, run: impl FnOnce(&mut JNIEnv, &JObject) -> jni::errors::Result<()>) {
    let context = unsafe { &*(user as *const Context) };
    let Ok(mut env) = context.vm.attach_current_thread_permanently() else { return };
    let _ = env.with_local_frame(8, |env| run(env, context.callback.as_obj()));
    if env.exception_check().unwrap_or(false) {
        let _ = env.exception_describe();
        let _ = env.exception_clear();
    }
}

extern "C" fn send(user: *mut c_void, data: *const u8, len: usize) {
    if data.is_null() {
        return;
    }
    let bytes = unsafe { std::slice::from_raw_parts(data, len) };
    call(user, |env, callback| {
        let array = env.byte_array_from_slice(bytes)?;
        env.call_method(callback, "send", "([B)V", &[JValue::Object(&array)])?;
        Ok(())
    });
}

extern "C" fn event(user: *mut c_void, event: *const LrdpEvent) {
    let Some(e) = (unsafe { event.as_ref() }) else { return };
    match e.kind {
        1 => call(user, |env, callback| {
            env.call_method(callback, "connected", "(II)V", &[JValue::Int(e.w), JValue::Int(e.h)])?;
            Ok(())
        }),
        2 if !e.data.is_null() => {
            // the picture of Android takes the fourth byte for the alpha: the computer says nothing in it, so it is made opaque
            let mut pixels = unsafe { std::slice::from_raw_parts(e.data, e.len) }.to_vec();
            pixels.iter_mut().skip(3).step_by(4).for_each(|a| *a = 255);
            call(user, |env, callback| {
                let array = env.byte_array_from_slice(&pixels)?;
                env.call_method(
                    callback,
                    "frame",
                    "(IIII[B)V",
                    &[JValue::Int(e.x), JValue::Int(e.y), JValue::Int(e.w), JValue::Int(e.h), JValue::Object(&array)],
                )?;
                Ok(())
            })
        }
        3 => {
            let text = if e.text.is_null() { String::new() } else { unsafe { CStr::from_ptr(e.text as *const c_char) }.to_string_lossy().into_owned() };
            call(user, |env, callback| {
                let text = env.new_string(&text)?;
                env.call_method(callback, "ended", "(Ljava/lang/String;)V", &[JValue::Object(&text)])?;
                Ok(())
            })
        }
        _ => {}
    }
}

fn text(env: &mut JNIEnv, value: &JString) -> Option<CString> {
    let s: String = env.get_string(value).ok()?.into();
    CString::new(s).ok()
}

/// Starts a session; 0 when it cannot be started.
#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_start<'local>(
    mut env: JNIEnv<'local>,
    _class: JClass<'local>,
    username: JString<'local>,
    password: JString<'local>,
    domain: JString<'local>,
    destination: JString<'local>,
    width: jint,
    height: jint,
    callback: JObject<'local>,
) -> jlong {
    let (Some(username), Some(password), Some(domain), Some(destination)) =
        (text(&mut env, &username), text(&mut env, &password), text(&mut env, &domain), text(&mut env, &destination))
    else {
        return 0;
    };
    let (Ok(vm), Ok(callback)) = (env.get_java_vm(), env.new_global_ref(callback)) else { return 0 };
    let context = Box::into_raw(Box::new(Context { vm, callback }));
    // the token of the RDCleanPath request: the Linager server knows the person by the session of the WebSocket, not by it
    let auth = CString::new("linager").unwrap_or_default();
    let params = LrdpParams {
        username: username.as_ptr(),
        password: password.as_ptr(),
        domain: domain.as_ptr(),
        destination: destination.as_ptr(),
        proxy_auth: auth.as_ptr(),
        width: width.clamp(0, u16::MAX as jint) as u16,
        height: height.clamp(0, u16::MAX as jint) as u16,
        sound: 0, // the sound of the remote desktop is not in the Android application yet
    };
    let session = unsafe { lrdp_start(&params, send, event, context as *mut c_void) };
    if session.is_null() {
        drop(unsafe { Box::from_raw(context) });
        return 0;
    }
    Box::into_raw(Box::new(Handle { session, context })) as jlong
}

fn session(handle: jlong) -> Option<*mut LrdpSession> {
    unsafe { (handle as *const Handle).as_ref() }.map(|h| h.session)
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_feed(env: JNIEnv, _class: JClass, handle: jlong, data: JByteArray) {
    let (Some(s), Ok(bytes)) = (session(handle), env.convert_byte_array(&data)) else { return };
    unsafe { lrdp_feed(s, bytes.as_ptr(), bytes.len()) }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_feedEnd(_env: JNIEnv, _class: JClass, handle: jlong) {
    if let Some(s) = session(handle) {
        unsafe { lrdp_feed_end(s) }
    }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_mouseMove(_env: JNIEnv, _class: JClass, handle: jlong, x: jint, y: jint) {
    if let Some(s) = session(handle) {
        lrdp_mouse_move(s, x.clamp(0, u16::MAX as jint) as u16, y.clamp(0, u16::MAX as jint) as u16)
    }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_mouseButton(_env: JNIEnv, _class: JClass, handle: jlong, button: jint, down: jboolean) {
    if let Some(s) = session(handle) {
        lrdp_mouse_button(s, button as c_int, c_int::from(down != 0))
    }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_wheel(_env: JNIEnv, _class: JClass, handle: jlong, dx: jint, dy: jint) {
    if let Some(s) = session(handle) {
        lrdp_wheel(s, dx as c_int, dy as c_int)
    }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_key(_env: JNIEnv, _class: JClass, handle: jlong, scancode: jint, extended: jboolean, down: jboolean) {
    if let Some(s) = session(handle) {
        lrdp_key(s, scancode.clamp(0, 255) as u8, c_int::from(extended != 0), c_int::from(down != 0))
    }
}

#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_unicode(_env: JNIEnv, _class: JClass, handle: jlong, scalar: jint, down: jboolean) {
    if let Some(s) = session(handle) {
        lrdp_unicode(s, scalar as u32, c_int::from(down != 0))
    }
}

/// Ends the session and frees it; blocks until its thread has ended, so it is not called from a callback.
#[no_mangle]
pub extern "system" fn Java_app_linager_android_data_RdpNative_stop(_env: JNIEnv, _class: JClass, handle: jlong) {
    if handle == 0 {
        return;
    }
    let handle = unsafe { Box::from_raw(handle as *mut Handle) };
    unsafe { lrdp_stop(handle.session) };
    // the last callbacks came before the stop returned
    drop(unsafe { Box::from_raw(handle.context) });
}
