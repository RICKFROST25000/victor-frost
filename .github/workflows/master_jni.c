/* Rebuilt from the disassembly of the v7a libsixbridge.so (class
 * com.masterdnssix.Native). Java signatures were read from its JNI table. */
#include <jni.h>

extern int   MasterStart(int id, const char *cfg);
extern void  MasterStop(int id);
extern int   MasterRunning(int id);
extern int   MasterResponding(int id);
extern char *MasterError(int id);
extern void  MasterFree(char *p);
extern int   hev_socks5_tunnel_main(const char *cfg_path, int tun_fd);
extern void  hev_socks5_tunnel_quit(void);

#define FN(name) JNIEXPORT JNICALL Java_com_masterdnssix_Native_##name

jint FN(start)(JNIEnv *e, jclass c, jint id, jstring cfg) {
  if (!cfg) return -2;
  const char *s = (*e)->GetStringUTFChars(e, cfg, 0);
  if (!s) return -2;
  int r = MasterStart(id, s);
  (*e)->ReleaseStringUTFChars(e, cfg, s);
  return r;
}
void FN(stop)(JNIEnv *e, jclass c, jint id) { MasterStop(id); }
jint FN(running)(JNIEnv *e, jclass c, jint id) { return MasterRunning(id); }
jint FN(responding)(JNIEnv *e, jclass c, jint id) { return MasterResponding(id); }
jstring FN(error)(JNIEnv *e, jclass c, jint id) {
  char *p = MasterError(id);
  jstring r = (*e)->NewStringUTF(e, p ? p : "");
  MasterFree(p);
  return r;
}
jint FN(runTun)(JNIEnv *e, jclass c, jstring cfg, jint fd) {
  if (!cfg) return -1;
  const char *s = (*e)->GetStringUTFChars(e, cfg, 0);
  if (!s) return -1;
  int r = hev_socks5_tunnel_main(s, fd);
  (*e)->ReleaseStringUTFChars(e, cfg, s);
  return r;
}
void FN(stopTun)(JNIEnv *e, jclass c) { hev_socks5_tunnel_quit(); }
