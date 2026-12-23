#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_core_read.h>
struct task_struct {
 int pid,tgid;
 unsigned long long start_boottime;
 struct task_struct *real_parent;
 char comm[16];
} __attribute__((preserve_access_index));
struct event {
 __u64 ns,start,parent_start,cgroup;
 __u32 pid,parent,uid,gid,kind,version;
 char comm[16];
};
_Static_assert(sizeof(struct event)==72,"ABI");
struct { __uint(type,BPF_MAP_TYPE_RINGBUF); __uint(max_entries,1<<20); } events SEC(".maps");
struct { __uint(type,BPF_MAP_TYPE_ARRAY); __uint(max_entries,4); __type(key,__u32); __type(value,__u64); } stats SEC(".maps");
static __always_inline void count(__u32 k){
 __u64 *v=bpf_map_lookup_elem(&stats,&k);
 if(v)__sync_fetch_and_add(v,1);
}
static __always_inline int emit(struct task_struct *t,int kind){
 char name[16]={};
 count(0);
 bpf_core_read(name,sizeof(name),&t->comm);
 if(name[0]!=115||name[1]!=101||name[2]!=110||name[3]!=116||name[4]!=105||name[5]!=110||name[6]!=101||name[7]!=108||name[8]!=45||name[9]!=108||name[10]!=97||name[11]!=98||name[12]!=0||BPF_CORE_READ(t,pid)!=BPF_CORE_READ(t,tgid)){count(1);return 0;}
 struct event *e=bpf_ringbuf_reserve(&events,sizeof(*e),0);
 if(!e){count(2);return 0;}
 struct task_struct *p=BPF_CORE_READ(t,real_parent);
 e->ns=bpf_ktime_get_ns();
 e->start=BPF_CORE_READ(t,start_boottime);
 e->parent_start=BPF_CORE_READ(p,start_boottime);
 e->pid=BPF_CORE_READ(t,pid);
 e->parent=BPF_CORE_READ(p,pid);
 e->cgroup=bpf_get_current_cgroup_id();
 __u64 id=bpf_get_current_uid_gid();
 e->uid=id;e->gid=id>>32;e->kind=kind;e->version=1;
 __builtin_memcpy(e->comm,name,16);
 bpf_ringbuf_submit(e,0);
 count(3);return 0;
}
SEC("raw_tp/sched_process_exec") int executed(struct bpf_raw_tracepoint_args *ctx){return emit((void*)ctx->args[0],1);}
SEC("raw_tp/sched_process_fork") int created(struct bpf_raw_tracepoint_args *ctx){return emit((void*)ctx->args[1],2);}
SEC("raw_tp/sched_process_exit") int exited(struct bpf_raw_tracepoint_args *ctx){return emit((void*)ctx->args[0],3);}
// x86-64 syscall ABI. Copy only the exact lab pathname or IPv4 prefix.
struct pt_regs { unsigned long si,dx; } __attribute__((preserve_access_index));
SEC("raw_tp/sys_enter") int attempts(struct bpf_raw_tracepoint_args *ctx){
 unsigned long nr=ctx->args[1];
 if(nr!=257 && nr!=42)return 0;
 char n[16]={};
 bpf_get_current_comm(n,sizeof(n));
 if(n[0]!=115||n[1]!=101||n[2]!=110||n[3]!=116||n[4]!=105||n[5]!=110||n[6]!=101||n[7]!=108||n[8]!=45||n[9]!=108||n[10]!=97||n[11]!=98||n[12]!=0)return 0;
 struct pt_regs *r=(void*)ctx->args[0];
 void *ptr=(void*)BPF_CORE_READ(r,si);
 unsigned long arg=BPF_CORE_READ(r,dx);
 int kind;
 if(nr==257){
 char path[20]={};
 if(bpf_probe_read_user_str(path,sizeof(path),ptr)!=19)return 0;
 if(path[0]!=47||path[1]!=116||path[2]!=109||path[3]!=112||path[4]!=47||path[5]!=115||path[6]!=101||path[7]!=110||path[8]!=116||path[9]!=105||path[10]!=110||path[11]!=101||path[12]!=108||path[13]!=46||path[14]!=116||path[15]!=101||path[16]!=115||path[17]!=116)return 0;
 kind=(arg&3)==0?4:5;
 }else{
 struct {__u16 family,port;__u32 addr;} a={};
 if(arg<16||bpf_probe_read_user(&a,sizeof(a),ptr)||a.family!=2||a.addr!=0x0100007f)return 0;
 int port=__builtin_bswap16(a.port);
 if(port!=19000&&port!=19001)return 0;
 kind=port==19000?6:7;
 }
 return emit((void*)bpf_get_current_task(),kind);
}
char LICENSE[] SEC("license")="GPL";

