package todo

import (
	"maps"
	"sync"
)

type List struct {
	tasks  map[int]Task
	nextId int
	mtx    sync.RWMutex
}

func NewList() *List {
	return &List{
		tasks:  make(map[int]Task),
		nextId: 1,
	}
}

func (l *List) AddTask(task Task) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task.Id = l.nextId
	l.nextId++

	l.tasks[task.Id] = task

	return nil
}

func (l *List) GetTask(id int) (Task, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[id]

	if !ok {
		return Task{}, ErrTaskNotFound
	}

	return task, nil
}

func (l *List) ListTasks() map[int]Task {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	tmp := make(map[int]Task)

	maps.Copy(tmp, l.tasks)

	return tmp
}

func (l *List) ListUncompletedTasks() map[int]Task {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	tmp := make(map[int]Task)

	for k, v := range l.tasks {
		if !v.Completed {
			tmp[k] = v
		}
	}

	return tmp
}

func (l *List) ListCompletedTask() map[int]Task {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	tmp := make(map[int]Task)

	for k, v := range l.tasks {
		if v.Completed {
			tmp[k] = v
		}
	}

	return tmp
}

func (l *List) CompleteTask(id int) (Task, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[id]

	if !ok {
		return Task{}, ErrTaskNotFound
	}

	task.Complete()

	l.tasks[id] = task

	return task, nil
}

func (l *List) UncompleteTask(id int) (Task, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	task, ok := l.tasks[id]

	if !ok {
		return Task{}, ErrTaskNotFound
	}

	task.Uncomplete()

	l.tasks[id] = task

	return task, nil
}

func (l *List) Delete(id int) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.tasks[id]; !ok {
		return ErrTaskNotFound
	}

	delete(l.tasks, id)
	return nil
}
