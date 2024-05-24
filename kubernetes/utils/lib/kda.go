package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/fatih/color"
)

func main() {
	kubeNamespace := "ns-datalake"
	runCommand(kubeNamespace)
}
func runCommand(kubeNamespace string) {
	manifestFile := flag.String("f", "", "Path to the Kubernetes manifest file")
	flag.Parse()

	if *manifestFile == "" {
		fmt.Println("Please specify the manifest file path using -f flag")
		return
	}

	fmt.Println("Manifest file is " + *manifestFile)

	err := runKubectlCommand("diff", *manifestFile, kubeNamespace)
	if err != nil && !strings.Contains(err.Error(), "exit status 1") {
		fmt.Printf("Error running kubectl diff: %s\n", err)
		fmt.Printf(": %s\n", err.Error())
		return
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Do you want to apply these changes? (y/n): ")
	response, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading input: %s\n", err)
		return
	}
	if response[0] == 'y' || response[0] == 'Y' {
		applyCmd := exec.Command("kubectl", "apply", "-f", *manifestFile, "-n", kubeNamespace)
		applyOutput, err := applyCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Error applying changes: %s\n", err)
			return
		}
		fmt.Println("Changes applied: ")
		fmt.Println(string(applyOutput))
	} else {
		fmt.Println("Apply aborted. ")
	}

}

func runKubectlCommand(command, file, namespace string) error {
	cmd := exec.Command("kubectl", command, "-f", file, "--namespace", namespace)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	scanner := bufio.NewScanner(&out)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			switch line[0] {
			case '+':
				color.New(color.FgGreen).Println(line)
			case '-':
				color.New(color.FgRed).Println(line)
			default:
				color.New(color.FgWhite).Println(line)
			}
		}
	}
	return err
}
