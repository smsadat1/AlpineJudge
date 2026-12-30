package pkg

func Testmaker() {

	// 1. Keep waiting for jobs over RMQ

	/*
		2. When job arrives

			Step1: Check op
			Step2: Pass the generator code inside container worker
			Step3: Stream .in .out pairs to S3
			Step4: Exit and destroy container worker
			Step5: Send back result
	*/

	// 3. Keep waiting for jobs over RMQ
}
