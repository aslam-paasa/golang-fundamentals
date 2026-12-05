package main

/**
 * File Handling in Go
 * - Go provides the os package to work with files and directories.
 * - We can open, read, write, create, get information, and delete files.
 * - The bufio package helps read and write data efficiently using buffers.
 */

/**
 * 1. Opening a File
 *    - os.Open() opens an existing file for reading.
 *    - It returns a file pointer and an error.
 *    - If an error occurs, panic(err) stops the program.
 */
// f, err := os.Open("example.txt")
// if err != nil {
// 	// log the error
// 	panic(err)
// }

/**
 * 2. Getting File Information
 *    - f.Stat() returns information about the opened file.
 *    - Name() returns the file name.
 *    - IsDir() checks whether it is a directory.
 *    - Size() returns the file size in bytes.
 *    - Mode() returns file permissions and file type.
 *    - ModTime() returns the last modification time.
 */
// fileInfo, err := f.Stat()
// if err != nil {
// 	// log the error
// 	panic(err)
// }

// fmt.Println("file name:", fileInfo.Name())
// fmt.Println("file or folder:", fileInfo.IsDir())
// fmt.Println("file size:", fileInfo.Size())
// fmt.Println("file permission:", fileInfo.Mode())
// fmt.Println("file modified at:", fileInfo.ModTime())

/**
 * 3. Reading a File Using os.Open()
 *    - os.Open() opens the file for reading.
 *    - defer f.Close() closes the file when the function finishes.
 *    - make([]byte, 12) creates a byte slice with 12 positions.
 *    - f.Read(buf) reads file data into the buffer.
 *    - d stores the number of bytes actually read.
 *    - string(buf[i]) converts a byte into a string.
 */
// f, err := os.Open("example.txt")
// if err != nil {
// 	panic(err)
// }

// defer f.Close()

// buf := make([]byte, 12)
// d, err := f.Read(buf)
// if err != nil {
// 	panic(err)
// }

// for i := 0; i < d; i++ {
// 	println("data", d, string(buf[i]))
// }

/**
 * 4. Reading the Entire File
 *    - os.ReadFile() reads the complete file into memory.
 *    - It returns the file content as a byte slice.
 *    - string(data) converts the byte slice into a string.
 *    - Useful when the file is small enough to read at once.
 */
// data, err := os.ReadFile("example.txt")
// if err != nil {
// 	panic(err)
// }

// fmt.Println(string(data))

/**
 * 5. Reading Folder Contents
 *    - os.Open("../") opens the parent directory.
 *    - ReadDir(-1) reads all entries from the directory.
 *    - range iterates through the returned entries.
 *    - Name() returns the file or folder name.
 *    - IsDir() checks whether the entry is a directory.
 *    - defer dir.Close() closes the opened directory.
 */
// dir, err := os.Open("../")
// if err != nil {
// 	panic(err)
// }

// defer dir.Close()

// fileInfo, err := dir.ReadDir(-1)

// for _, fi := range fileInfo {
// 	fmt.Println(fi.Name(), fi.IsDir())
// }

/**
 * 6. Creating a File and Writing Data
 *    - os.Create() creates a new file.
 *    - If the file already exists, its content is cleared.
 *    - WriteString() writes string data into the file.
 *    - []byte converts a string into a byte slice.
 *    - Write() writes byte data into the file.
 *    - defer f.Close() closes the file when the function finishes.
 */
// f, err := os.Create("example2.txt")
// if err != nil {
// 	panic(err)
// }

// defer f.Close()

// f.WriteString("hi go")
// f.WriteString("nice language")
// bytes := []byte("Hello Golang")
// f.Write(bytes)

/**
 * 7. Reading and Writing Files Using Streaming
 *    - Streaming reads and writes data in small pieces.
 *    - Useful when working with large files.
 *    - sourceFile is the file from which data is read.
 *    - destFile is the file where data is written.
 *    - bufio.NewReader() creates a buffered reader.
 *    - bufio.NewWriter() creates a buffered writer.
 *
 *    ReadByte():
 *    - Reads one byte from the source file.
 *    - Returns the byte and an error.
 *
 *    WriteByte():
 *    - Writes one byte into the destination file.
 *
 *    Flush():
 *    - Writes buffered data to the destination file.
 *    - Must be called to ensure buffered data is written.
 */
// sourceFile, err := os.Open("example.txt")
// if err != nil {
// 	panic(err)
// }

// defer sourceFile.Close()

// destFile, err := os.Create("example2.txt")
// if err != nil {
// 	panic(err)
// }

// defer destFile.Close()

// reader := bufio.NewReader(sourceFile)
// writer := bufio.NewWriter(destFile)

// for {
// 	b, err := reader.ReadByte()
// 	if err != nil {
// 		/**
// 		 * EOF means the reader has reached the end of the file.
// 		 * Other errors should be handled separately.
// 		 */
// 		if err.Error() != "EOF" {
// 			panic(err)
// 		}

// 		break
// 	}

// 	e := writer.WriteByte(b)
// 	if e != nil {
// 		panic(e)
// 	}

// }

// writer.Flush()

// fmt.Println("written to new file succesfully")

/**
 * 8. Deleting a File
 *    - os.Remove() deletes a file or an empty directory.
 *    - It takes the file path as an argument.
 *    - If the file cannot be deleted, it returns an error.
 */
// sourceFile, err := os.Open("example2.txt")
// if err != nil {
// 	panic(err)
// }

// defer sourceFile.Close()

// err := os.Remove("example2.txt")
// if err != nil {
// 	panic(err)
// }

// fmt.Println(" file deleted successfully")