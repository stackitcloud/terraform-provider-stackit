package composite

type User struct {
	ID   int
	Name string
}

type UserAlias = User

type CustomUser User

type GenericBox[T any] struct {
	Value T
}

type Wrapper struct {
	User User
}

func failingCases() {
	_ = User{1, "Alice"}       // want "composite: struct literal must specify field keys"
	_ = &User{1, "Alice"}      // want "composite: struct literal must specify field keys"
	_ = UserAlias{1, "Alice"}  // want "composite: struct literal must specify field keys"
	_ = CustomUser{1, "Alice"} // want "composite: struct literal must specify field keys"
	_ = GenericBox[int]{42}    // want "composite: struct literal must specify field keys"
	_ = struct {               // want "composite: struct literal must specify field keys"
		ID   int
		Name string
	}{1, "Alice"}
	_ = []User{{ID: 1, Name: "Alice"}, {2, "Bob"}} // want "composite: struct literal must specify field keys"
	_ = []User{{1, "Alice"}}                       // want "composite: struct literal must specify field keys"
	_ = []*User{{1, "Alice"}}                      // want "composite: struct literal must specify field keys"
	_ = map[string]User{"first": {1, "Alice"}}     // want "composite: struct literal must specify field keys"
	_ = Wrapper{User: User{1, "Alice"}}            // want "composite: struct literal must specify field keys"
	_ = struct{ User }{User{ID: 1, Name: "Alice"}} // want "composite: struct literal must specify field keys"
}

func passingCases() {
	_ = User{ID: 1, Name: "Alice"}
	_ = User{Name: "Bob"}
	_ = User{}
	_ = &User{}
	_ = UserAlias{ID: 1, Name: "Alice"}
	_ = CustomUser{ID: 1, Name: "Alice"}
	_ = GenericBox[int]{Value: 42}
	_ = struct{}{}
	_ = struct {
		ID   int
		Name string
	}{ID: 1, Name: "Alice"}
	_ = []User{{ID: 1, Name: "Alice"}, {}}
	_ = []*User{{ID: 1, Name: "Alice"}, {}}
	_ = map[string]User{"first": {ID: 1, Name: "Alice"}}
	_ = Wrapper{User: User{ID: 1, Name: "Alice"}}
	_ = struct{ User }{User: User{ID: 1, Name: "Alice"}}
}
