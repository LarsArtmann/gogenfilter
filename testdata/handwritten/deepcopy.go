package main

// NewUser returns an empty User. A hand-written deepcopy.go mixes constructor
// and helper functions in with the DeepCopy methods, which is exactly what a
// marker-less deepcopy-gen output never does.
func NewUser() *User {
	return &User{}
}

// DeepCopy returns a copy of the User.
func (u *User) DeepCopy() *User {
	if u == nil {
		return nil
	}

	out := new(User)
	*out = *u

	return out
}

func (u *User) DeepCopyInto(out *User) {
	*out = *u
}
