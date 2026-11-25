# BeReal - My Solution

Please describe here what you want us to know about your solution, for example:

## Why did you choose to this solution.

Usuaally reads should be much more than writes, but we was assuming that they are all equally frequent.
So we wanted to make all operations O(1) and not O(n).

## Have you considered other approaches, and compare their pros/cons.

Evolution of solutions:

1. Slice of posts
2. Slice of posts + bitmap of live posts
3. Slice of posts + bitmap of live posts + chunks of posts (final solution)

## Any bugs you have found and fixed.

1. The handler copies the front picture URL into the back picture URL
2. All errors from the service are returned as `Unknown` instead of `InvalidArgument`

   ```
   $ grpcurl -plaintext -import-path protodef -proto discovery/v1/services.proto \
   -d '{}' \
   localhost:8080 discovery.v1.DiscoveryService/AddPost
   ERROR:
   Code: Unknown
   Message: invalid request:
   ```

   ```
   $ grpcurl -plaintext -import-path protodef -proto discovery/v1/services.proto \
   -d '{}' \
   localhost:8080 discovery.v1.DiscoveryService/AddPost
   ERROR:
   Code: InvalidArgument
   Message: post is required
   ```

3. `Server.Close` now calls `service.Close`
4. `getPageSize` now falls back to the default for `PAGE_SIZE=0`
5. Moved id generation to the service layer:

   ```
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
   ```

## Analyze the time & memory complexity of your solution, etc.

Time:

- `AddPost`: O(1)
- `DeletePost`: O(1)
- `GetPosts`: O(page size + d / 64), where d is the number of deleted posts that the page skips

Memory:

- Posts: O(live posts). A chunk of 1,024 slots is released when it is full and all its posts are deleted.
- Bitmap: 1 bit for each post ID ever issued (about 125 KB per million). It is never released.

Known limit: the bitmap has one level, so a very long row of deleted posts is skipped 64 posts per step. More levels would make this O(log n).

This is not perfect, and i still want to improve it, but i it is super late and i want to sleep. It was fun to do! Thanks for this experience!