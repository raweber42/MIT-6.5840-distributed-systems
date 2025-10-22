package mr

import (
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"

	"6.5840/mr/logger"
)

type Coordinator struct {
	// Your definitions here.
	fileStatus map[string]int // INFO: 0 is new, 1 is mapped, 2 is done
	nReduce    int
}

func (c *Coordinator) GiveWork(args *AskForWorkArgs, reply *AskForWorkReply) error {
	logger.Log.Infof("COORDINATOR: Worker #%v called 'AskForWork'", args.WorkerId)

	for name, status := range c.fileStatus {
		switch status {
		case 0:
			reply.WorkType = "map" // TODO: more sophisticated please
			reply.Filename = name
			reply.ReduceTasks = c.nReduce
		case 1:
			reply.WorkType = "reduce" // TODO: more sophisticated please
			reply.Filename = name     // TODO: Go on here! Should use one of the split files! Or loop over all of them??
			// reply.ReduceTasks = c.nReduce
		case 2:
			logger.Log.Debugf("COORDINATOR: File %v is finished with status 2, all work done, proceeding to next file", name)
		}
	}

	// TODO: This does not explicitly say that no more work is to be done,
	// it just doesn't respond to the worker anymore. Is that the correct way?
	return nil
}

func (c *Coordinator) DoneMapping(args *DoneMappingArgs, reply *DoneMappingReply) error {
	logger.Log.Infof("COORDINATOR: Worker #%v called 'DoneWork'", args.WorkerId)

	// Mark file as "mapped"
	c.fileStatus[args.Filename] = 1
	logger.Log.Infof("COORDINATOR: File %s called MAP successfully", args.Filename)

	return nil
}

// start a thread that listens for RPCs from worker.go
func (c *Coordinator) server() {
	_ = rpc.Register(c)
	rpc.HandleHTTP()
	//l, e := net.Listen("tcp", ":1234")
	sockname := coordinatorSock()
	os.Remove(sockname)
	l, e := net.Listen("unix", sockname)
	if e != nil {
		log.Fatal("listen error:", e)
	}
	logger.Log.Info("COORDINATOR: Coordinator starts listening on socket:", sockname)
	go http.Serve(l, nil)
}

// main/mrcoordinator.go calls Done() periodically to find out
// if the entire job has finished.
func (c *Coordinator) Done() bool {
	for idx := range c.fileStatus {
		if c.fileStatus[idx] != 2 {
			logger.Log.Info("COORDINATOR: Done() has been called to check whether the coordinator is done. Right now the value is:", false)
			return false
		}
	}

	logger.Log.Info("COORDINATOR: Done() has been called to check whether the coordinator is done. Right now the value is:", true)
	return true
}

// create a Coordinator.
// main/mrcoordinator.go calls this function.
// nReduce is the number of reduce tasks to use.
func MakeCoordinator(files []string, nReduce int) *Coordinator {
	fileMap := make(map[string]int, len(files))
	for _, f := range files {
		fileMap[f] = 0
	}

	c := Coordinator{fileMap, nReduce}

	logger.Log.Info("COORDINATOR: Created coordinator...")

	// Your code here.
	// TODO: Divide intermediate keys in nReduce buckets -> Each mapper should create nReduce intermediate files for consumption by the reduce tasks.
	logger.Log.Info("Files are: ", files)

	c.server()
	return &c
}
