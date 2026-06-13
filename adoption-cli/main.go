// adoption-cli reports how widely the platform's golden path has been adopted
// across one or more Kubernetes clusters. It counts workloads that carry the
// platform.golden-path label against the total, per namespace and per cluster,
// so a platform team can see who is on the paved road and who is not.
//
// Usage:
//
//	adoption-cli --contexts primary,secondary
//
// It uses the current kubeconfig and the named contexts.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

const goldenPathLabel = "platform.golden-path"

type row struct {
	clusterContext string
	namespace      string
	total          int
	onGoldenPath   int
}

func clientForContext(kubeconfig, ctxName string) (*kubernetes.Clientset, error) {
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		&clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfig},
		&clientcmd.ConfigOverrides{CurrentContext: ctxName},
	).ClientConfig()
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(cfg)
}

func scan(ctxName string, cs *kubernetes.Clientset) ([]row, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	deploys, err := cs.AppsV1().Deployments("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	byNS := map[string]*row{}
	for _, d := range deploys.Items {
		r, ok := byNS[d.Namespace]
		if !ok {
			r = &row{clusterContext: ctxName, namespace: d.Namespace}
			byNS[d.Namespace] = r
		}
		r.total++
		if d.Labels[goldenPathLabel] == "true" {
			r.onGoldenPath++
		}
	}

	out := make([]row, 0, len(byNS))
	for _, r := range byNS {
		out = append(out, *r)
	}
	return out, nil
}

func main() {
	kubeconfig := flag.String("kubeconfig", clientcmd.RecommendedHomeFile, "path to kubeconfig")
	contexts := flag.String("contexts", "", "comma-separated list of kube contexts to scan")
	flag.Parse()

	if *contexts == "" {
		fmt.Fprintln(os.Stderr, "error: --contexts is required, e.g. --contexts primary,secondary")
		os.Exit(2)
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "CLUSTER\tNAMESPACE\tON GOLDEN PATH\tTOTAL\tADOPTION")

	var grandOn, grandTotal int
	for _, ctxName := range strings.Split(*contexts, ",") {
		ctxName = strings.TrimSpace(ctxName)
		cs, err := clientForContext(*kubeconfig, ctxName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip context %q: %v\n", ctxName, err)
			continue
		}
		rows, err := scan(ctxName, cs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan context %q: %v\n", ctxName, err)
			continue
		}
		for _, r := range rows {
			grandOn += r.onGoldenPath
			grandTotal += r.total
			fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%s\n",
				r.clusterContext, r.namespace, r.onGoldenPath, r.total, pct(r.onGoldenPath, r.total))
		}
	}
	fmt.Fprintf(tw, "ALL\t*\t%d\t%d\t%s\n", grandOn, grandTotal, pct(grandOn, grandTotal))
	_ = tw.Flush()
}

func pct(on, total int) string {
	if total == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d%%", on*100/total)
}
