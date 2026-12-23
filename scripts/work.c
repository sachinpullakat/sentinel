#include <arpa/inet.h>
#include <fcntl.h>
#include <unistd.h>
#include <stdlib.h>
#include <stdio.h>
#include <time.h>
int main(int argc,char **argv){
 int n=argc>1?atoi(argv[1]):1;
 volatile const char *path="/tmp/sentinel.test";
 if(path[0]!='/')return 4;
 for(int i=0;i<n;i++){
 for(int j=0;j<2;j++){
 #ifdef POD_LAB
 int f=open((const char*)path,O_CREAT|(j?O_WRONLY:O_RDONLY),0600);
#else
 int f=open((const char*)path,j?O_WRONLY:O_RDONLY);
#endif
 if(f<0)return 2;
 close(f);
 int s=socket(AF_INET,SOCK_STREAM,0);
 if(s<0)return 3;
 struct sockaddr_in addr={.sin_family=AF_INET,.sin_port=htons(19000+j),.sin_addr.s_addr=htonl(INADDR_LOOPBACK)};
 connect(s,(void*)&addr,sizeof(addr));
 close(s);
 }
 if(argc>2)usleep(atoi(argv[2]));
 }
}
