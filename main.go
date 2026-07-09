package main
import "fmt"
type Task struct{
	ID int
	TITLE string
	COMPLETE bool
}

func addtask(tasks []Task,nextid int) []Task{
var titles string
fmt.Print("Enter the title of your task:")
fmt.Scan(&titles)
if titles == "" {
		fmt.Println("Task title cannot be empty.")
		return tasks
	}
tasks=append(tasks,Task{ID:nextid,TITLE:titles,COMPLETE:false})
return tasks
}

func viewtask(tasks []Task){
if len(tasks) == 0 {
fmt.Println("No tasks available.")
return
}
fmt.Println("----All Tasks----")
for _,value:=range tasks{
	fmt.Printf("ID:%v | Title:%v | Completed:%v \n",value.ID,value.TITLE,value.COMPLETE)
}
}

func updatetask(tasks []Task) []Task {
	if len(tasks) == 0 {
		fmt.Println("No tasks available.")
		return tasks
	}

	var id int
	fmt.Print("Enter the ID of the task to be modified: ")
	fmt.Scan(&id)

	var changedtitle string
	fmt.Print("Enter the new title: ")
	fmt.Scan(&changedtitle)

	if changedtitle == "" {
		fmt.Println("Task title cannot be empty.")
		return tasks
	}

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].TITLE = changedtitle
			fmt.Println("Task updated successfully.")
			return tasks
		}
	}

	fmt.Println("Task not found.")
	return tasks
}
func markcomplete(tasks []Task) []Task {
	if len(tasks) == 0 {
		fmt.Println("No tasks available.")
		return tasks
	}

	var id int
	fmt.Print("Enter the ID of the completed task: ")
	fmt.Scan(&id)

	for i, task := range tasks {
		if task.ID == id {

			if task.COMPLETE {
				fmt.Println("Task is already completed.")
				return tasks
			}

			tasks[i].COMPLETE = true
			fmt.Println("Task marked as completed.")
			return tasks
		}
	}

	fmt.Println("Task not found.")
	return tasks
}

func deletetask(tasks []Task) []Task {
	if len(tasks) == 0 {
	fmt.Println("No tasks available.")
	return tasks
}
	var id int

	fmt.Print("Enter the ID of the task to be deleted: ")
	fmt.Scan(&id)

for i, task := range tasks {
if task.ID == id {
tasks = append(tasks[:i], tasks[i+1:]...)
fmt.Println("Task deleted successfully.")
return tasks
}
}
fmt.Println("Task not found.")
return tasks
}



func findtaskbyid(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks available.")
		return
	}

	var id int
	fmt.Print("Enter the ID of the task you want to view: ")
	fmt.Scan(&id)

	for _, task := range tasks {
		if task.ID == id {
			fmt.Println("The task is:")
			fmt.Printf("ID:%d | Title:%s | Completed:%v\n",
				task.ID,
				task.TITLE,
				task.COMPLETE,
			)
			return
		}
	}

	fmt.Println("Task not found.")
}

func main(){
var tasks []Task
var nextid int=1

for {
fmt.Println("----Task Manager----")
fmt.Println("1.Add Task")
fmt.Println("2.View Task")
fmt.Println("3.Update Task")
fmt.Println("4.Mark Complete")
fmt.Println("5.Delete Task")
fmt.Println("6.Find Task By ID")
fmt.Println("7.Exit")
var choice int
fmt.Print("Enter Your Choice:")
fmt.Scan(&choice)
switch choice{
case 1:
	tasks=addtask(tasks,nextid)
	nextid++
case 2:
	viewtask(tasks)
case 3:
    tasks=updatetask(tasks)
case 4:
	tasks=markcomplete(tasks)
case 5:
	tasks=deletetask(tasks)
case 6:
	findtaskbyid(tasks)
case 7:
	fmt.Println("Thank you for using cli task manager")
    return 	
default:
	fmt.Println("Invalid choice. Please enter a number between 1 and 7.")
}

}

}