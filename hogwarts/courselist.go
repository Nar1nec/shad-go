//go:build !solution

package hogwarts

func GetCourseList(prereqs map[string][]string) []string {

	countCourse := make(map[string]int, len(prereqs))
	for key, courseList := range prereqs {
		countCourse[key] = len(courseList)
	}

	dependsOn := make(map[string][]string, len(prereqs))
	for key, courseList := range prereqs {
		for _, course := range courseList {
			dependsOn[course] = append(dependsOn[course], key)

			if _, ok := countCourse[course]; !ok {
				countCourse[course] = 0
			}
		}
	}

	var queue []string
	for key, value := range countCourse {
		if value == 0 {
			queue = append(queue, key)
		}
	}

	var result []string
	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]

		for _, value := range dependsOn[item] {
			countCourse[value]--
			if countCourse[value] == 0 {
				queue = append(queue, value)
			}
		}
		result = append(result, item)
	}

	if len(result) != len(countCourse) {
		panic("Cycle detected")
	}

	return result
}
