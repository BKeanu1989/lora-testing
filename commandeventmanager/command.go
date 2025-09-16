package commandeventmanager

import (
	"fmt"
	"strings"
)

type Listener[T any] func(T)

type Manager[T any] interface {
  Add(n string, l Listener[T])
  Run()
}

type Command struct {
  Kind string
  Args []string
}


type BaseManager[T any] struct {
  lst map[string][]Listener[T]
}

func (m *BaseManager[T]) Invoke(n string, args T) {
  for _, ls := range m.lst[n] {
    ls(args)
  }
}

func (m *BaseManager[T]) Add(n string, l Listener[T]) {
  m.lst[n] = append(m.lst[n], l)
}

type CommandEventManager struct {
  BaseManager[*Command]
}

func (m *CommandEventManager) Run() { 
  var (
    inp string
    args Command
  )

  fmt.Scanln(&inp)

  cmd := strings.Split(inp, ":")
  
  if l := len(cmd); l == 0 {
    m.Invoke("no-command", nil)
  } else if l > 1 {
    args.Args = strings.Split(cmd[1], " ")
  }
  
  args.Kind = cmd[0]

  m.Invoke("any-command", &args)
  m.Invoke(args.Kind, &args)
}

func NewCommandEventManager() *CommandEventManager {
  return &CommandEventManager{
    BaseManager: BaseManager[*Command]{
      lst: make(map[string][]Listener[*Command]),
    },
  }
}