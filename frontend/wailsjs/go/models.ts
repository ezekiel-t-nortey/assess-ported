export namespace api {
	
	export class ImportStudentsResult {
	    imported: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportStudentsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = source["imported"];
	    }
	}
	export class SchoolInformation {
	    name: string;
	    address: string;
	    logoPath: string;
	    email: string;
	    primaryPhone: string;
	    secondaryPhone: string;
	    category: string;
	    stream: number;
	
	    static createFrom(source: any = {}) {
	        return new SchoolInformation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.logoPath = source["logoPath"];
	        this.email = source["email"];
	        this.primaryPhone = source["primaryPhone"];
	        this.secondaryPhone = source["secondaryPhone"];
	        this.category = source["category"];
	        this.stream = source["stream"];
	    }
	}
	export class SchoolInformationPatch {
	    name?: string;
	    address?: string;
	    logoPath?: string;
	    email?: string;
	    primaryPhone?: string;
	    secondaryPhone?: string;
	    category?: string;
	    stream?: number;
	
	    static createFrom(source: any = {}) {
	        return new SchoolInformationPatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.logoPath = source["logoPath"];
	        this.email = source["email"];
	        this.primaryPhone = source["primaryPhone"];
	        this.secondaryPhone = source["secondaryPhone"];
	        this.category = source["category"];
	        this.stream = source["stream"];
	    }
	}

}

export namespace domain {
	
	export class OverallAverageTrend {
	    term: string;
	    academicYear: string;
	    overallAverage: number;
	
	    static createFrom(source: any = {}) {
	        return new OverallAverageTrend(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.overallAverage = source["overallAverage"];
	    }
	}
	export class AggregateDistribution {
	    category: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new AggregateDistribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.count = source["count"];
	    }
	}
	export class DepartmentPerformance {
	    department: string;
	    studentId: string;
	    fullName: string;
	    class: string;
	    averageScore: number;
	
	    static createFrom(source: any = {}) {
	        return new DepartmentPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.department = source["department"];
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.class = source["class"];
	        this.averageScore = source["averageScore"];
	    }
	}
	export class GradeDistribution {
	    grade: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new GradeDistribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.grade = source["grade"];
	        this.count = source["count"];
	    }
	}
	export class SubjectPerformance {
	    subject: string;
	    averageScore: number;
	    passRate: number;
	    distinctionRate: number;
	    totalResults: number;
	
	    static createFrom(source: any = {}) {
	        return new SubjectPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.subject = source["subject"];
	        this.averageScore = source["averageScore"];
	        this.passRate = source["passRate"];
	        this.distinctionRate = source["distinctionRate"];
	        this.totalResults = source["totalResults"];
	    }
	}
	export class StudentPerformance {
	    studentId: string;
	    fullName: string;
	    averageScore: number;
	
	    static createFrom(source: any = {}) {
	        return new StudentPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.averageScore = source["averageScore"];
	    }
	}
	export class AcademicPerformance {
	    overallAverage: number;
	    passRate: number;
	    distinctionRate: number;
	    failureRate: number;
	    totalSubjectResults: number;
	    highestStudent: StudentPerformance;
	    lowestStudent: StudentPerformance;
	    highestSubject: SubjectPerformance;
	    lowestSubject: SubjectPerformance;
	    gradeDistribution: GradeDistribution[];
	    subjectPerformance: SubjectPerformance[];
	    bestStudentsByDepartment: DepartmentPerformance[];
	    aggregateDistribution: AggregateDistribution[];
	    overallAverageTrend: OverallAverageTrend[];
	
	    static createFrom(source: any = {}) {
	        return new AcademicPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.overallAverage = source["overallAverage"];
	        this.passRate = source["passRate"];
	        this.distinctionRate = source["distinctionRate"];
	        this.failureRate = source["failureRate"];
	        this.totalSubjectResults = source["totalSubjectResults"];
	        this.highestStudent = this.convertValues(source["highestStudent"], StudentPerformance);
	        this.lowestStudent = this.convertValues(source["lowestStudent"], StudentPerformance);
	        this.highestSubject = this.convertValues(source["highestSubject"], SubjectPerformance);
	        this.lowestSubject = this.convertValues(source["lowestSubject"], SubjectPerformance);
	        this.gradeDistribution = this.convertValues(source["gradeDistribution"], GradeDistribution);
	        this.subjectPerformance = this.convertValues(source["subjectPerformance"], SubjectPerformance);
	        this.bestStudentsByDepartment = this.convertValues(source["bestStudentsByDepartment"], DepartmentPerformance);
	        this.aggregateDistribution = this.convertValues(source["aggregateDistribution"], AggregateDistribution);
	        this.overallAverageTrend = this.convertValues(source["overallAverageTrend"], OverallAverageTrend);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ClassPerformance {
	    class: string;
	    totalStudents: number;
	    averageScore: number;
	    highestScore: number;
	    lowestScore: number;
	
	    static createFrom(source: any = {}) {
	        return new ClassPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.totalStudents = source["totalStudents"];
	        this.averageScore = source["averageScore"];
	        this.highestScore = source["highestScore"];
	        this.lowestScore = source["lowestScore"];
	    }
	}
	export class GenderPerformance {
	    gender: string;
	    totalStudents: number;
	    averageScore: number;
	
	    static createFrom(source: any = {}) {
	        return new GenderPerformance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gender = source["gender"];
	        this.totalStudents = source["totalStudents"];
	        this.averageScore = source["averageScore"];
	    }
	}
	export class ReportStatistics {
	    totalStudents: number;
	    totalResults: number;
	    averageScore: number;
	    highestScore: number;
	    lowestScore: number;
	
	    static createFrom(source: any = {}) {
	        return new ReportStatistics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalStudents = source["totalStudents"];
	        this.totalResults = source["totalResults"];
	        this.averageScore = source["averageScore"];
	        this.highestScore = source["highestScore"];
	        this.lowestScore = source["lowestScore"];
	    }
	}
	export class ClassReport {
	    class: string;
	    term: string;
	    academicYear: string;
	    statistics: ReportStatistics;
	    subjectPerformance: SubjectPerformance[];
	    gradeDistribution: GradeDistribution[];
	    genderPerformance: GenderPerformance[];
	    topStudents: StudentPerformance[];
	    students: StudentPerformance[];
	
	    static createFrom(source: any = {}) {
	        return new ClassReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.statistics = this.convertValues(source["statistics"], ReportStatistics);
	        this.subjectPerformance = this.convertValues(source["subjectPerformance"], SubjectPerformance);
	        this.gradeDistribution = this.convertValues(source["gradeDistribution"], GradeDistribution);
	        this.genderPerformance = this.convertValues(source["genderPerformance"], GenderPerformance);
	        this.topStudents = this.convertValues(source["topStudents"], StudentPerformance);
	        this.students = this.convertValues(source["students"], StudentPerformance);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Remark {
	    studentId: string;
	    fullName: string;
	    _class: string;
	    year: string;
	    term: string;
	    vacationDate: string;
	    reopeningDate: string;
	    conduct: string;
	    interest: string;
	    attendance: string;
	    remarks: string;
	    promoted: string;
	    tution: number;
	    feeding: number;
	
	    static createFrom(source: any = {}) {
	        return new Remark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this._class = source["_class"];
	        this.year = source["year"];
	        this.term = source["term"];
	        this.vacationDate = source["vacationDate"];
	        this.reopeningDate = source["reopeningDate"];
	        this.conduct = source["conduct"];
	        this.interest = source["interest"];
	        this.attendance = source["attendance"];
	        this.remarks = source["remarks"];
	        this.promoted = source["promoted"];
	        this.tution = source["tution"];
	        this.feeding = source["feeding"];
	    }
	}
	export class Result {
	    studentId: string;
	    fullName: string;
	    gender: string;
	    subject: string;
	    _class: string;
	    term: string;
	    academicYear: string;
	    test1: number;
	    groupWork: number;
	    test2: number;
	    project: number;
	    subTotal: number;
	    classScore: number;
	    exam: number;
	    examScore: number;
	    total: number;
	    grade: string;
	    position: string;
	    remarks: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.gender = source["gender"];
	        this.subject = source["subject"];
	        this._class = source["_class"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.test1 = source["test1"];
	        this.groupWork = source["groupWork"];
	        this.test2 = source["test2"];
	        this.project = source["project"];
	        this.subTotal = source["subTotal"];
	        this.classScore = source["classScore"];
	        this.exam = source["exam"];
	        this.examScore = source["examScore"];
	        this.total = source["total"];
	        this.grade = source["grade"];
	        this.position = source["position"];
	        this.remarks = source["remarks"];
	    }
	}
	export class StudentResults {
	    studentId: string;
	    fullName: string;
	    gender: string;
	    totalScore: number;
	    averageScore: number;
	    rawScore: number;
	    aggregate: number;
	    position: string;
	    results: Result[];
	
	    static createFrom(source: any = {}) {
	        return new StudentResults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.gender = source["gender"];
	        this.totalScore = source["totalScore"];
	        this.averageScore = source["averageScore"];
	        this.rawScore = source["rawScore"];
	        this.aggregate = source["aggregate"];
	        this.position = source["position"];
	        this.results = this.convertValues(source["results"], Result);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ClassResultsResponse {
	    class: string;
	    term: string;
	    academicYear: string;
	    students: StudentResults[];
	    remarks: Remark[];
	
	    static createFrom(source: any = {}) {
	        return new ClassResultsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.students = this.convertValues(source["students"], StudentResults);
	        this.remarks = this.convertValues(source["remarks"], Remark);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SheetFile {
	    name: string;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new SheetFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.id = source["id"];
	    }
	}
	export class DBFiles {
	    backendFolderId: string;
	    studentsFolderId: string;
	    resultsFolderId: string;
	    sbaFolderId: string;
	    mockFolderId: string;
	    studentsSpreadsheet: string;
	    resultsSpreadSheet: string;
	    masterSbaSpreadsheet: string;
	    masterMockResult: string;
	    mockScoreSheet: string;
	    sheetFiles: SheetFile[];
	
	    static createFrom(source: any = {}) {
	        return new DBFiles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backendFolderId = source["backendFolderId"];
	        this.studentsFolderId = source["studentsFolderId"];
	        this.resultsFolderId = source["resultsFolderId"];
	        this.sbaFolderId = source["sbaFolderId"];
	        this.mockFolderId = source["mockFolderId"];
	        this.studentsSpreadsheet = source["studentsSpreadsheet"];
	        this.resultsSpreadSheet = source["resultsSpreadSheet"];
	        this.masterSbaSpreadsheet = source["masterSbaSpreadsheet"];
	        this.masterMockResult = source["masterMockResult"];
	        this.mockScoreSheet = source["mockScoreSheet"];
	        this.sheetFiles = this.convertValues(source["sheetFiles"], SheetFile);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DashboardData {
	    totalStudents: number;
	    totalClasses: number;
	    activeStudents: number;
	    resultsProcessed: number;
	    mockCandidates: number;
	    currentTerm: string;
	    currentAcademicYear: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalStudents = source["totalStudents"];
	        this.totalClasses = source["totalClasses"];
	        this.activeStudents = source["activeStudents"];
	        this.resultsProcessed = source["resultsProcessed"];
	        this.mockCandidates = source["mockCandidates"];
	        this.currentTerm = source["currentTerm"];
	        this.currentAcademicYear = source["currentAcademicYear"];
	    }
	}
	
	
	
	export class MockResult {
	    studentId: string;
	    fullName: string;
	    mockNumber: number;
	    academicYear: string;
	    subject: string;
	    score: number;
	    grade: string;
	    position: string;
	    remarks: string;
	
	    static createFrom(source: any = {}) {
	        return new MockResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.mockNumber = source["mockNumber"];
	        this.academicYear = source["academicYear"];
	        this.subject = source["subject"];
	        this.score = source["score"];
	        this.grade = source["grade"];
	        this.position = source["position"];
	        this.remarks = source["remarks"];
	    }
	}
	export class OnboardingResult {
	    databaseFiles: DBFiles;
	    isRecovering: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OnboardingResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.databaseFiles = this.convertValues(source["databaseFiles"], DBFiles);
	        this.isRecovering = source["isRecovering"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class ReportFilters {
	    term: string;
	    academicYear: string;
	    class?: string;
	    subject?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReportFilters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.class = source["class"];
	        this.subject = source["subject"];
	    }
	}
	
	
	export class ResultSlipSettings {
	    totalAttendance: number;
	    vacationDate: string;
	    nextTermBegins: string;
	    tuition: number;
	    feeding: number;
	
	    static createFrom(source: any = {}) {
	        return new ResultSlipSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalAttendance = source["totalAttendance"];
	        this.vacationDate = source["vacationDate"];
	        this.nextTermBegins = source["nextTermBegins"];
	        this.tuition = source["tuition"];
	        this.feeding = source["feeding"];
	    }
	}
	export class ResultSlipSchool {
	    name: string;
	    address: string;
	    logoPath: string;
	    email: string;
	    primaryPhone: string;
	    secondaryPhone: string;
	
	    static createFrom(source: any = {}) {
	        return new ResultSlipSchool(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.logoPath = source["logoPath"];
	        this.email = source["email"];
	        this.primaryPhone = source["primaryPhone"];
	        this.secondaryPhone = source["secondaryPhone"];
	    }
	}
	export class ResultSlipData {
	    school: ResultSlipSchool;
	    settings: ResultSlipSettings;
	
	    static createFrom(source: any = {}) {
	        return new ResultSlipData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.school = this.convertValues(source["school"], ResultSlipSchool);
	        this.settings = this.convertValues(source["settings"], ResultSlipSettings);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class SBABackupVerification {
	    className: string;
	    term: string;
	    academicYear: string;
	    valid: boolean;
	    expectedChecksum: string;
	    calculatedChecksum: string;
	    totalChunks: number;
	    receivedChunks: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SBABackupVerification(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.className = source["className"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.valid = source["valid"];
	        this.expectedChecksum = source["expectedChecksum"];
	        this.calculatedChecksum = source["calculatedChecksum"];
	        this.totalChunks = source["totalChunks"];
	        this.receivedChunks = source["receivedChunks"];
	        this.message = source["message"];
	    }
	}
	export class SBAClass {
	    name: string;
	    spreadsheetId: string;
	
	    static createFrom(source: any = {}) {
	        return new SBAClass(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.spreadsheetId = source["spreadsheetId"];
	    }
	}
	export class SBAStudentResult {
	    studentId: string;
	    fullName: string;
	    subjectScores: Record<string, number>;
	    total: number;
	    average: number;
	    rawScore: number;
	    aggregate: number;
	    position: string;
	
	    static createFrom(source: any = {}) {
	        return new SBAStudentResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.subjectScores = source["subjectScores"];
	        this.total = source["total"];
	        this.average = source["average"];
	        this.rawScore = source["rawScore"];
	        this.aggregate = source["aggregate"];
	        this.position = source["position"];
	    }
	}
	export class SBAClassResults {
	    class: string;
	    subjects: string[];
	    students: SBAStudentResult[];
	
	    static createFrom(source: any = {}) {
	        return new SBAClassResults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.subjects = source["subjects"];
	        this.students = this.convertValues(source["students"], SBAStudentResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SBAIndividualResult {
	    studentId: string;
	    fullName: string;
	    gender: string;
	    test1: number;
	    groupWork: number;
	    test2: number;
	    project: number;
	    subTotal: number;
	    classScore: number;
	    exam: number;
	    examScore: number;
	    totalScore: number;
	    grade: string;
	    position: string;
	    remarks: string;
	
	    static createFrom(source: any = {}) {
	        return new SBAIndividualResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.studentId = source["studentId"];
	        this.fullName = source["fullName"];
	        this.gender = source["gender"];
	        this.test1 = source["test1"];
	        this.groupWork = source["groupWork"];
	        this.test2 = source["test2"];
	        this.project = source["project"];
	        this.subTotal = source["subTotal"];
	        this.classScore = source["classScore"];
	        this.exam = source["exam"];
	        this.examScore = source["examScore"];
	        this.totalScore = source["totalScore"];
	        this.grade = source["grade"];
	        this.position = source["position"];
	        this.remarks = source["remarks"];
	    }
	}
	export class SBASubjectResult {
	    classAverage: number;
	    boysAverage: number;
	    girlsAverage: number;
	    students: SBAIndividualResult[];
	
	    static createFrom(source: any = {}) {
	        return new SBASubjectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.classAverage = source["classAverage"];
	        this.boysAverage = source["boysAverage"];
	        this.girlsAverage = source["girlsAverage"];
	        this.students = this.convertValues(source["students"], SBAIndividualResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SBAResultsResponse {
	    term: string;
	    academicYear: string;
	    _class: string;
	    results: Record<string, SBASubjectResult>;
	
	    static createFrom(source: any = {}) {
	        return new SBAResultsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this._class = source["_class"];
	        this.results = this.convertValues(source["results"], SBASubjectResult, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class SBATeacher {
	    email: string;
	    name: string;
	    role: string;
	
	    static createFrom(source: any = {}) {
	        return new SBATeacher(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.name = source["name"];
	        this.role = source["role"];
	    }
	}
	export class SchoolReport {
	    term: string;
	    academicYear: string;
	    statistics: ReportStatistics;
	    classPerformance: ClassPerformance[];
	    subjectPerformance: SubjectPerformance[];
	    gradeDistribution: GradeDistribution[];
	    genderPerformance: GenderPerformance[];
	
	    static createFrom(source: any = {}) {
	        return new SchoolReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.statistics = this.convertValues(source["statistics"], ReportStatistics);
	        this.classPerformance = this.convertValues(source["classPerformance"], ClassPerformance);
	        this.subjectPerformance = this.convertValues(source["subjectPerformance"], SubjectPerformance);
	        this.gradeDistribution = this.convertValues(source["gradeDistribution"], GradeDistribution);
	        this.genderPerformance = this.convertValues(source["genderPerformance"], GenderPerformance);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Student {
	    student_id: string;
	    full_name: string;
	    class: string;
	    gender: string;
	    created_at: number;
	    updated_at: number;
	
	    static createFrom(source: any = {}) {
	        return new Student(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.student_id = source["student_id"];
	        this.full_name = source["full_name"];
	        this.class = source["class"];
	        this.gender = source["gender"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class StudentInput {
	    student_id?: string;
	    fullName: string;
	    klass: string;
	    gender: string;
	
	    static createFrom(source: any = {}) {
	        return new StudentInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.student_id = source["student_id"];
	        this.fullName = source["fullName"];
	        this.klass = source["klass"];
	        this.gender = source["gender"];
	    }
	}
	
	
	export class StudentTermResults {
	    class: string;
	    term: string;
	    academicYear: string;
	    results: Result[];
	    remark?: Remark;
	
	    static createFrom(source: any = {}) {
	        return new StudentTermResults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.results = this.convertValues(source["results"], Result);
	        this.remark = this.convertValues(source["remark"], Remark);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SubjectReport {
	    class: string;
	    subject: string;
	    term: string;
	    academicYear: string;
	    statistics: ReportStatistics;
	    gradeDistribution: GradeDistribution[];
	    genderPerformance: GenderPerformance[];
	    students: StudentPerformance[];
	
	    static createFrom(source: any = {}) {
	        return new SubjectReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.class = source["class"];
	        this.subject = source["subject"];
	        this.term = source["term"];
	        this.academicYear = source["academicYear"];
	        this.statistics = this.convertValues(source["statistics"], ReportStatistics);
	        this.gradeDistribution = this.convertValues(source["gradeDistribution"], GradeDistribution);
	        this.genderPerformance = this.convertValues(source["genderPerformance"], GenderPerformance);
	        this.students = this.convertValues(source["students"], StudentPerformance);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace google {
	
	export class ResultFilters {
	    Term: string;
	    AcademicYear: string;
	    Class: string;
	
	    static createFrom(source: any = {}) {
	        return new ResultFilters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Term = source["Term"];
	        this.AcademicYear = source["AcademicYear"];
	        this.Class = source["Class"];
	    }
	}

}

export namespace repositories {
	
	export class MockResultFilters {
	    mockNumber: number;
	    academicYear: string;
	
	    static createFrom(source: any = {}) {
	        return new MockResultFilters(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mockNumber = source["mockNumber"];
	        this.academicYear = source["academicYear"];
	    }
	}
	export class ResultResonseData {
	    results?: domain.Result[];
	    remarks?: domain.Remark[];
	
	    static createFrom(source: any = {}) {
	        return new ResultResonseData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], domain.Result);
	        this.remarks = this.convertValues(source["remarks"], domain.Remark);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace store {
	
	export class DBFiles {
	    backendFolderId: string;
	    studentsFolderId: string;
	    resultsFolderId: string;
	    sbaFolderId: string;
	    mockFolderId: string;
	    studentsSpreadsheet: string;
	    resultsSpreadSheet: string;
	    masterSbaSpreadsheet: string;
	    masterMockResult: string;
	    mockScoreSheet: string;
	    sheetFiles: domain.SheetFile[];
	
	    static createFrom(source: any = {}) {
	        return new DBFiles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backendFolderId = source["backendFolderId"];
	        this.studentsFolderId = source["studentsFolderId"];
	        this.resultsFolderId = source["resultsFolderId"];
	        this.sbaFolderId = source["sbaFolderId"];
	        this.mockFolderId = source["mockFolderId"];
	        this.studentsSpreadsheet = source["studentsSpreadsheet"];
	        this.resultsSpreadSheet = source["resultsSpreadSheet"];
	        this.masterSbaSpreadsheet = source["masterSbaSpreadsheet"];
	        this.masterMockResult = source["masterMockResult"];
	        this.mockScoreSheet = source["mockScoreSheet"];
	        this.sheetFiles = this.convertValues(source["sheetFiles"], domain.SheetFile);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class School {
	    name: string;
	    address: string;
	    logoPath: string;
	    email: string;
	    primaryPhone: string;
	    secondaryPhone: string;
	    category: string;
	    stream: number;
	    password: string;
	    isActivated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new School(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.logoPath = source["logoPath"];
	        this.email = source["email"];
	        this.primaryPhone = source["primaryPhone"];
	        this.secondaryPhone = source["secondaryPhone"];
	        this.category = source["category"];
	        this.stream = source["stream"];
	        this.password = source["password"];
	        this.isActivated = source["isActivated"];
	    }
	}
	export class Settings {
	    currentTerm: string;
	    currentAcademicYear: string;
	    totalAttendance: number;
	    vacationDate: string;
	    nextTermBegins: string;
	    tuition: number;
	    feeding: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentTerm = source["currentTerm"];
	        this.currentAcademicYear = source["currentAcademicYear"];
	        this.totalAttendance = source["totalAttendance"];
	        this.vacationDate = source["vacationDate"];
	        this.nextTermBegins = source["nextTermBegins"];
	        this.tuition = source["tuition"];
	        this.feeding = source["feeding"];
	    }
	}
	export class SettingsPatch {
	    currentTerm?: string;
	    currentAcademicYear?: string;
	    totalAttendance?: number;
	    vacationDate?: string;
	    nextTermBegins?: string;
	    tuition?: number;
	    feeding?: number;
	
	    static createFrom(source: any = {}) {
	        return new SettingsPatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentTerm = source["currentTerm"];
	        this.currentAcademicYear = source["currentAcademicYear"];
	        this.totalAttendance = source["totalAttendance"];
	        this.vacationDate = source["vacationDate"];
	        this.nextTermBegins = source["nextTermBegins"];
	        this.tuition = source["tuition"];
	        this.feeding = source["feeding"];
	    }
	}
	export class TeacherAssignment {
	    className: string;
	    teacherName: string;
	    teacherEmail: string;
	    subject?: string;
	
	    static createFrom(source: any = {}) {
	        return new TeacherAssignment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.className = source["className"];
	        this.teacherName = source["teacherName"];
	        this.teacherEmail = source["teacherEmail"];
	        this.subject = source["subject"];
	    }
	}
	export class StoreData {
	    school: School;
	    settings: Settings;
	    academicYears: string[];
	    dbFiles: DBFiles;
	    driveStartPageToken: string;
	    teacherAssignments: TeacherAssignment[];
	
	    static createFrom(source: any = {}) {
	        return new StoreData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.school = this.convertValues(source["school"], School);
	        this.settings = this.convertValues(source["settings"], Settings);
	        this.academicYears = source["academicYears"];
	        this.dbFiles = this.convertValues(source["dbFiles"], DBFiles);
	        this.driveStartPageToken = source["driveStartPageToken"];
	        this.teacherAssignments = this.convertValues(source["teacherAssignments"], TeacherAssignment);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

