package test_go_pointers

import (
	"fmt"
	"testing"
	"time"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

func TestThroughputTest(t *testing.T) {
	/// Test with a batch of emails to check throughput
	//generate half good and half bad emails
	goodEmails := []string{}
	badEmails := []string{}
	for i := 0; i < 10000; i++ {
		goodEmails = append(goodEmails, fmt.Sprint("jayadityagaikwad+good", i, "@gmail.com"))
		// badEmails = append(badEmails, fmt.Sprint("jayadityagaikwad+bad", i, "@bossbadmail.com"))
	}
	emails := append(goodEmails, badEmails...)

	t1 := time.Now()
	recordchecker.VerifyBatch(emails)
	t2 := time.Now()
	timeTaken := t2.Sub(t1)
	t.Logf("Time taken to verify %d emails: %v", len(emails), timeTaken)

}
