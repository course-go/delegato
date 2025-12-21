package status

type Registry struct {
	name       string
	components map[string]State
}

func NewRegistry(name string) Registry {
	return Registry{
		name:       name,
		components: make(map[string]State),
	}
}

func (r *Registry) RegisterComponent(name string, state State) {
	r.components[name] = state
}

func (r *Registry) Status() Status {
	return Status{
		Name:       r.name,
		Components: r.components,
	}
}
