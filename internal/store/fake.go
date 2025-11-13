package store

import "api-test/internal/model"

type FakeStore struct {
	Tasks  []model.Task
	NextID int64
	Err    error
}

func (f *FakeStore) Create(title string) (model.Task, error) {
	if f.Err != nil {
		return model.Task{}, f.Err
	}
	f.NextID++
	t := model.Task{ID: f.NextID, Title: title}
	f.Tasks = append(f.Tasks, t)
	return t, nil
}
func (f *FakeStore) List() ([]model.Task, error) { return f.Tasks, f.Err }
func (f *FakeStore) ByID(id int64) (model.Task, error) {
	if f.Err != nil {
		return model.Task{}, f.Err
	}
	for _, t := range f.Tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return model.Task{}, nil
}
func (f *FakeStore) SetDone(id int64, done bool) error {
	if f.Err != nil {
		return f.Err
	}
	for i := range f.Tasks {
		if f.Tasks[i].ID == id {
			f.Tasks[i].Done = done
		}
	}
	return nil
}
