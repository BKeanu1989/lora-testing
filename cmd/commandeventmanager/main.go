package main

import (
	"fmt"
	"lora-test-messages/commandeventmanager"
	"os"
	"strconv"
)




func main() {
	stdout := os.Stdout
  cem := commandeventmanager.NewCommandEventManager()
  
  cem.Add("no-command", func(_ *commandeventmanager.Command){
    fmt.Println("no command was recieved")
  })
  
  cem.Add("any-command", func(c *commandeventmanager.Command){
    fmt.Printf("the %s command was executed", c.Kind)
  })

  cem.Add("sum", func(c *commandeventmanager.Command){
    a, err := strconv.Atoi(c.Args[0])
    b, err2 := strconv.Atoi(c.Args[1])
	if err != nil || err2 != nil {
		fmt.Fprintln(stdout, "couldnt convert to nubmers" )
	}
    fmt.Printf("the sum result is: %d", a + b)
  })

  cem.Run()
}