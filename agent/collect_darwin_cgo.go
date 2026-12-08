//go:build darwin && cgo

package agent

/*
#include <mach/mach.h>
#include <mach/mach_host.h>
#include <sys/sysctl.h>
#include <sys/socket.h>
#include <net/if.h>
#include <net/route.h>
#include <net/if_dl.h>
#include <stdlib.h>
#include <string.h>

static int lg_cpu_ticks(uint64_t *busy, uint64_t *total) {
	host_cpu_load_info_data_t info;
	mach_msg_type_number_t count = HOST_CPU_LOAD_INFO_COUNT;
	mach_port_t host = mach_host_self();
	kern_return_t kr = host_statistics(host, HOST_CPU_LOAD_INFO, (host_info_t)&info, &count);
	mach_port_deallocate(mach_task_self(), host);
	if (kr != KERN_SUCCESS) return -1;
	uint64_t user = info.cpu_ticks[CPU_STATE_USER], sys = info.cpu_ticks[CPU_STATE_SYSTEM];
	uint64_t nice = info.cpu_ticks[CPU_STATE_NICE], idle = info.cpu_ticks[CPU_STATE_IDLE];
	*busy = user + sys + nice;
	*total = *busy + idle;
	return 0;
}

// the "memory used" of Activity Monitor: the memory of programs, the wired memory and the compressor
static int lg_mem_used(uint64_t *used) {
	vm_statistics64_data_t vm;
	mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
	mach_port_t host = mach_host_self();
	vm_size_t page = 0;
	kern_return_t kr = host_statistics64(host, HOST_VM_INFO64, (host_info64_t)&vm, &count);
	if (kr == KERN_SUCCESS) kr = host_page_size(host, &page);
	mach_port_deallocate(mach_task_self(), host);
	if (kr != KERN_SUCCESS) return -1;
	uint64_t app = vm.internal_page_count > vm.purgeable_count ? vm.internal_page_count - vm.purgeable_count : 0;
	*used = (app + vm.wire_count + vm.compressor_page_count) * (uint64_t)page;
	return 0;
}

typedef struct { char name[IFNAMSIZ]; uint64_t rx, tx; } lg_iface;

// the 64-bit traffic counters of the interfaces (getifaddrs has 32-bit ones, which wrap at 4 GB)
static int lg_ifaces(lg_iface *out, int max) {
	int mib[6] = { CTL_NET, PF_ROUTE, 0, 0, NET_RT_IFLIST2, 0 };
	size_t len = 0;
	if (sysctl(mib, 6, NULL, &len, NULL, 0) != 0) return 0;
	len += 4096;
	char *buf = malloc(len);
	if (buf == NULL) return 0;
	int n = 0;
	if (sysctl(mib, 6, buf, &len, NULL, 0) == 0) {
		char *p = buf, *end = buf + len;
		while (p + sizeof(struct if_msghdr) <= end && n < max) {
			struct if_msghdr *h = (struct if_msghdr *)p;
			if (h->ifm_msglen == 0) break;
			if (h->ifm_type == RTM_IFINFO2) {
				struct if_msghdr2 h2;
				memcpy(&h2, p, sizeof(h2));
				memset(&out[n], 0, sizeof(out[n]));
				if (if_indextoname(h2.ifm_index, out[n].name) != NULL) {
					out[n].rx = h2.ifm_data.ifi_ibytes;
					out[n].tx = h2.ifm_data.ifi_obytes;
					n++;
				}
			}
			p += h->ifm_msglen;
		}
	}
	free(buf);
	return n;
}
*/
import "C"

func readDarwinCounters() darwinCounters {
	var k darwinCounters
	var busy, total, used C.uint64_t
	if C.lg_cpu_ticks(&busy, &total) == 0 {
		k.busy, k.total = uint64(busy), uint64(total)
	}
	if C.lg_mem_used(&used) == 0 {
		k.memUsed = uint64(used)
	}
	var list [64]C.lg_iface
	n := int(C.lg_ifaces(&list[0], C.int(len(list))))
	k.net = make(map[string]netCounters, n)
	for i := range n {
		k.net[C.GoString(&list[i].name[0])] = netCounters{rx: uint64(list[i].rx), tx: uint64(list[i].tx)}
	}
	return k
}
