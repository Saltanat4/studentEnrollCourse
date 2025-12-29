package CourseRegistry

import "fmt"

type Student struct {
	ID      uint64
	Name    string
	Courses []string
}

type Registry struct {
	Students map[uint64]Student
}

func (r *Registry) AddStudent(student Student) {
	if _, exists := r.Students[student.ID]; exists {
		fmt.Println("Student ID must be unique")
		return
	}
	if student.Name == "" {
		fmt.Println("Student name is empty")
		return
	}

	r.Students[student.ID] = student
	fmt.Println("Student added")
}

func (r *Registry) EnrollCourse(Id uint64, course string) {
	student, exists := r.Students[Id]
	if !exists {
		fmt.Println("Student does not exist")
		return
	}
	if course == "" {
		fmt.Println("Student courses is empty")
		return
	}
	for _, c := range student.Courses {
		if c == course {
			fmt.Println("Student course is already enrolled")
			return
		}
	}

	student.Courses = append(student.Courses, course)
	r.Students[Id] = student
	fmt.Println("Course enrolled")
}

func (r *Registry) RemoveCourse(Id uint64, course string) {
	student, exists := r.Students[Id]
	if !exists {
		fmt.Println("Student does not exist")
		return
	}

	ind := -1
	for i, c := range student.Courses {
		if c == course {
			ind = i
			break
		}
	}

	if ind == -1 {
		fmt.Println("Student course does not exist")
		return
	}

	student.Courses = append(student.Courses[:ind], student.Courses[ind+1:]...)
	r.Students[Id] = student
	fmt.Println("Course removed")
}

func (r *Registry) ListStudents() []Student {
	res := make([]Student, 0, len(r.Students))
	for _, student := range r.Students {
		res = append(res, student)
	}
	return res
}

func (r *Registry) CoursesCount() map[string]int {
	s := make(map[string]int)

	for _, student := range r.Students {
		for _, course := range student.Courses {
			s[course]++
		}
	}
	return s
}

func Menu() {
	r := Registry{
		Students: make(map[uint64]Student),
	}

	r.AddStudent(Student{ID: 1, Name: "Alice", Courses: []string{"Go", "Databases"}})
	r.AddStudent(Student{ID: 2, Name: "Bob", Courses: []string{"Go"}})
	r.AddStudent(Student{ID: 3, Name: "Charlie", Courses: []string{}})

	running := true
	for running {
		fmt.Println("---COURSE MANAGEMENT SYSTEM---")
		fmt.Println("1. Add student")
		fmt.Println("2. Enroll course")
		fmt.Println("3. Remove course")
		fmt.Println("4. List students")
		fmt.Println("5. Course statistics")
		fmt.Println("6. Exit")

		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 1:

			var number uint64
			fmt.Print("Enter Student ID: ")
			fmt.Scan(&number)
			var name string
			fmt.Print("Enter Student Name: ")
			fmt.Scan(&name)
			r.AddStudent(Student{
				ID:   number,
				Name: name,
			})
		case 2:
			var number uint64
			fmt.Print("Enter Student ID: ")
			fmt.Scan(&number)
			var course string
			fmt.Print("Enter Student courses: ")
			fmt.Scan(&course)
			r.EnrollCourse(number, course)
		case 3:
			var number uint64
			fmt.Print("Enter Student ID: ")
			fmt.Scan(&number)
			var course string
			fmt.Print("Enter Student courses: ")
			fmt.Scan(&course)
			r.RemoveCourse(number, course)
		case 4:
			students := r.ListStudents()
			for _, s := range students {
				fmt.Println(s.ID, s.Name, s.Courses)
			}
		case 5:
			s := r.CoursesCount()
			for course, count := range s {
				fmt.Println(course, count)
			}
		case 6:
			running = false
		default:
			fmt.Println("Invalid choice")
		}
	}
}
