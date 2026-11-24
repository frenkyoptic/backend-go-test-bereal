# BeReal - My Solution

Please describe here what you want us to know about your solution, for example:
- Why did you choose to this solution.
- Have you considered other approaches, and compare their pros/cons.


- Any bugs you have found and fixed.
1. The handler copies the front picture URL into the back picture URL
2. All errors from the service are returned as `Unknown` instead of `InvalidArgument`
  frenky at macbookpro in ~/dev/experiment/backend-go-test-frenkyopticoptic (feat/discovery-service●●)
  $ grpcurl -plaintext -import-path protodef -proto discovery/v1/services.proto \
  -d '{}' \
  localhost:8080 discovery.v1.DiscoveryService/AddPost
  ERROR:
  Code: Unknown
  Message: invalid request:

frenky at macbookpro in ~/dev/experiment/backend-go-test-frenkyopticoptic (feat/discovery-service●)
$ grpcurl -plaintext -import-path protodef -proto discovery/v1/services.proto \
-d '{}' \
localhost:8080 discovery.v1.DiscoveryService/AddPost
ERROR:
Code: InvalidArgument
Message: post is required

3. Server.Close now calls service.Close
4. getPageSize now falls back to the default for PAGE_SIZE=0

5. Moved id generation to the service layer:
   goarch: arm64
   pkg: github.com/BeReal-Candidates/backend-go-test/util
   cpu: Apple M1
   BenchmarkIDGenerator
   BenchmarkIDGenerator-8           	32293285	        37.01 ns/op	      24 B/op	       1 allocs/op
   BenchmarkIDGeneratorParallel
   BenchmarkIDGeneratorParallel-8   	 9425955	       127.4 ns/op	      24 B/op	       1 allocs/op
   BenchmarkNewIDGenerator
   BenchmarkNewIDGenerator-8        	  930145	      1304 ns/op	    3336 B/op	       4 allocs/op
   PASS


- Analyze the time & memory complexity of your solution, etc.
